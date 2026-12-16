package rabbitjobs

import (
	"context"
	"errors"
	"log"
	"regexp"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rome-crypto/Aion/services/ingestion/internal/application"
)

type Tasks interface {
	PendingTask(context.Context) (application.Command, error)
	ConfirmTask(context.Context, application.Command) error
	ProcessTask(context.Context, application.Command, application.Stream) (dead bool, err error)
}

type Worker struct {
	URL, Workspace string
	Tasks          Tasks
	Decode         application.Stream
}

var command = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}/[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func (w Worker) Run(ctx context.Context) {
	disconnected := false
	for ctx.Err() == nil {
		// The PostgreSQL outbox remains available through broker downtime.
		_ = w.session(ctx, func() {
			if disconnected {
				log.Print("background import worker connected")
				disconnected = false
			}
		})
		if !disconnected && ctx.Err() == nil {
			log.Print("background import worker unavailable; retrying")
			disconnected = true
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (w Worker) session(ctx context.Context, connected func()) error {
	conn, err := amqp.DialConfig(w.URL, amqp.Config{
		Heartbeat: 10 * time.Second,
		Dial:      amqp.DefaultDial(3 * time.Second),
	})
	if err != nil {
		return err
	}
	defer func() { conn.CloseDeadline(time.Now().Add(2 * time.Second)) }()
	channel, err := conn.Channel()
	if err != nil {
		return err
	}
	queue := "aion.import.v1." + w.Workspace
	if _, err = channel.QueueDeclare(queue+".dead", true, false, false, false, amqp.Table{"x-max-length": int32(1000)}); err != nil {
		return err
	}
	if _, err = channel.QueueDeclare(queue, true, false, false, false, amqp.Table{
		"x-single-active-consumer":  true,
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": queue + ".dead",
	}); err != nil {
		return err
	}
	if err = channel.Confirm(false); err != nil {
		return err
	}
	returned := channel.NotifyReturn(make(chan amqp.Return, 1))
	if err = channel.Qos(1, 0, false); err != nil {
		return err
	}
	deliveries, err := channel.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	connected()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case delivery, ok := <-deliveries:
			if !ok {
				return errors.New("import deliveries stopped")
			}
			if err = w.consume(ctx, delivery); err != nil {
				return err
			}
		case <-tick.C:
			if err = w.dispatch(ctx, channel, queue, returned); err != nil {
				return err
			}
		}
	}
}

func (w Worker) dispatch(ctx context.Context, channel *amqp.Channel, queue string, returned <-chan amqp.Return) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd, err := w.Tasks.PendingTask(ctx)
	if err != nil || cmd.ID == "" {
		return err
	}
	confirmation, err := channel.PublishWithDeferredConfirmWithContext(ctx, "", queue, true, false, amqp.Publishing{
		ContentType: "text/plain", DeliveryMode: amqp.Persistent, Body: []byte(cmd.ID + "/" + cmd.Generation),
	})
	if err != nil {
		return err
	}
	accepted, err := confirmation.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !accepted {
		return errors.New("broker did not confirm import command")
	}
	// RabbitMQ sends basic.return before its confirm for an unroutable command.
	select {
	case <-returned:
		return errors.New("broker did not route import command")
	default:
		return w.Tasks.ConfirmTask(ctx, cmd)
	}
}

func (w Worker) consume(ctx context.Context, delivery amqp.Delivery) error {
	if len(delivery.Body) != 73 || !command.Match(delivery.Body) {
		return delivery.Ack(false)
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	dead, err := w.Tasks.ProcessTask(ctx, application.Command{
		ID: string(delivery.Body[:36]), Generation: string(delivery.Body[37:]),
	}, w.Decode)
	if err != nil {
		return err
	}
	if dead {
		return delivery.Reject(false)
	}
	return delivery.Ack(false)
}

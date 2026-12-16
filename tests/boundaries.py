"""Check production import edges, independent of file layout inside each package."""
import subprocess

edges = subprocess.check_output([
    'go', 'list', '-f', '{{.Name}} {{join .Imports " "}}',
    './services/ingestion/internal/...', './cli/...'], text=True)
for line in edges.splitlines():
    package, *imports = line.split()
    for dep in imports:
        if package in ('application', 'domain', 'main'):
            assert dep not in ('database/sql', 'github.com/lib/pq'), dep
        if '/ingestion/internal/' in dep:
            allowed = {'domain': (), 'application': ('domain',), 'main': ()}
            assert dep.split('/')[-1] in allowed.get(package, ('domain', 'application')), line

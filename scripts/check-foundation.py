from pathlib import Path
import json
import re

ROOT = Path(__file__).resolve().parents[1]
required = ['README.md','README.ru.md','AGENTS.md','ROADMAP.md','LICENSE','docs/SPECIFICATION.md','docs/SPECIFICATION.en.md','docs/ARCHITECTURE.md','docs/THREAT_MODEL.md','docs/adr/README.md','compose.yaml','opencode.jsonc','.env.example','.gitignore','.github/workflows/foundation.yml']
for name in required:
    assert (ROOT / name).is_file(), f'Missing {name}'
spec = (ROOT / 'docs/SPECIFICATION.md').read_text(encoding='utf-8')
assert list(map(int, re.findall(r'^## (\d+)\.', spec, re.M))) == list(range(1,43)), 'Specification sections missing or out of order'
config = json.loads((ROOT / 'opencode.jsonc').read_text(encoding='utf-8'))
assert 'permissions' in config and 'permission' not in config, 'Expected OpenCode V2 configuration'
skills = list((ROOT / '.agents/skills').glob('*/SKILL.md'))
index = (ROOT / '.agents/README.md').read_text(encoding='utf-8')
expected = set(re.findall(r'^- `([a-z0-9-]+)`', index, re.M))
assert len(expected) >= 21 and expected == {p.parent.name for p in skills}, 'Skill index mismatch'
for path in skills:
    body = path.read_text(encoding='utf-8')
    assert body.startswith('---\nname: ' + path.parent.name + '\n') and 'description:' in body and '\n---\n' in body, str(path)
for path in ROOT.rglob('*.md'):
    if '.git' in path.parts:
        continue
    body = path.read_text(encoding='utf-8')
    for link in re.findall(r'\[[^\]\n]+\]\(([^()\s]+)\)', body):
        if '://' in link or link.startswith('#'):
            continue
        target = link.split('#')[0]
        if target:
            assert (path.parent / target).exists(), f'Broken local link {path}: {link}'
print(f'Foundation checks passed: 42 spec sections, {len(skills)} skills, required files and local Markdown links.')

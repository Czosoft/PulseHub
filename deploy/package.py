"""Build the Compose distribution, standalone agents and offline preview."""
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED, ZipInfo
import hashlib
import base64
import io
import tarfile

root = Path(__file__).resolve().parent.parent
dist = root / 'dist'
build = root / 'build'
dist.mkdir(exist_ok=True)
build.mkdir(exist_ok=True)

def read(name):
    data = (root / name).read_bytes()
    if name.endswith(('.sh', '.service')):
        data = data.replace(b'\r\n', b'\n')
    if name.endswith(('.cmd', '.ps1', '.txt')):
        data = data.replace(b'\r\n', b'\n').replace(b'\n', b'\r\n')
    if name.endswith('.txt'):
        data = data.decode('utf-8-sig').encode('utf-8-sig')
    return data

def package(name, files, output=build):
    path = output / ('PulseHub-' + name + '.zip')
    with ZipFile(path, 'w', ZIP_DEFLATED) as z:
        for key, data in files.items():
            entry = ZipInfo(key)
            entry.create_system = 3
            executable = key.endswith(('.sh', 'linux-amd64'))
            entry.external_attr = (0o100755 if executable else 0o100644) << 16
            z.writestr(entry, data, compress_type=ZIP_DEFLATED)
        z.writestr('SHA256SUMS', ''.join(hashlib.sha256(data).hexdigest() + '  ' + key + '\n' for key, data in files.items()))
    with ZipFile(path) as z:
        assert z.testzip() is None
        assert not any(n.endswith(('agent.json', 'hub.json', '.key')) for n in z.namelist())
    print(path.name, path.stat().st_size)

def hub_layer(arch):
    # Store Linux modes and numeric ownership inside the archive, even on Windows.
    payload = io.BytesIO()
    with tarfile.open(fileobj=payload, mode='w:gz') as archive:
        binary = read('build/pulse-hub-linux-' + arch)
        entry = tarfile.TarInfo('hub')
        entry.size = len(binary)
        entry.mode = 0o755
        archive.addfile(entry, io.BytesIO(binary))
        data = tarfile.TarInfo('data/')
        data.type = tarfile.DIRTYPE
        data.mode = 0o700
        data.uid = data.gid = 10001
        archive.addfile(data)
        seed = tarfile.TarInfo('data/.keep')
        seed.uid = seed.gid = 10001
        archive.addfile(seed, io.BytesIO())
    return payload.getvalue()

def preview():
    html = read('cmd/hub/web/index.html')
    icon = b'data:image/svg+xml;base64,' + base64.b64encode(read('cmd/hub/web/pulse.svg'))
    html = html.replace(b'pulse.svg',icon)
    html = html.replace(b'<link rel="stylesheet" href="/style.css">', b'<style>'+read('cmd/hub/web/style.css')+b'</style>')
    html = html.replace(b'<script src="/theme.js"></script>', b'<script>'+read('cmd/hub/web/theme.js')+b'</script>')
    html = html.replace(b'<script src="/app.js"></script>', b'<script>'+read('cmd/hub/web/app.js')+b'</script>')
    (build / 'preview.html').write_bytes(html)

preview()
license_text = read('LICENSE')
hub = {
    'LICENSE': license_text,
    '.env': read('deploy/hub/.env.example'),
    'compose.yaml': read('deploy/hub/compose.yaml'),
    'image/Dockerfile': read('deploy/hub/Dockerfile'),
    '先读我.txt': read('deploy/hub.txt'),
}
for arch in ('amd64', 'arm64'):
    hub[f'image/hub-{arch}.tar.gz'] = hub_layer(arch)
package('Hub-Docker', hub, dist)
update = {name: data for name, data in hub.items() if name != '.env'}
update['先读我.txt'] = read('deploy/update.txt')
package('Hub-Update', update)
only = {'LICENSE': license_text, '__main__.py': read('deploy/update_hub.py'),
        '先读我.txt': read('deploy/hub-only.txt')}
for arch in ('amd64', 'arm64'):
    only[f'payload/hub-{arch}.tar.gz'] = hub[f'image/hub-{arch}.tar.gz']
package('Hub-Only', only)
windows = {
    'agent.exe': read('build/pulse-agent-windows-amd64.exe'),
    'Start-Agent.cmd': read('deploy/Start-Agent.cmd'),
    'Install-Agent.cmd': read('deploy/Install-Agent.cmd'),
    '先读我.txt': b'\r\n\r\n'.join((read('deploy/windows.txt'), license_text,
                                read('deploy/LICENSE-x-sys.txt').decode('utf-8-sig').encode('utf-8'))),
}
linux = {'LICENSE':license_text, '先读我.txt':read('deploy/linux.txt')}
for n in ['build/pulse-agent-linux-amd64','deploy/start-agent.sh','deploy/install-agent.sh']:
    linux[Path(n).name] = read(n)
full = {'先读我.txt': read('deploy/quickstart.txt'), 'preview.html':read('build/preview.html')}
for role, files in [('Hub-Docker',hub),('Agent-Windows-x64',windows),('Agent-Linux-x64',linux)]:
    if role!='Hub-Docker':
        package(role, files, dist)
    full.update({role+'/'+key:v for key,v in files.items()})
package('x64', full)
source = {f: read(f) for f in ['go.mod','go.sum','compose.yaml','Dockerfile','Dockerfile.offline','.dockerignore','.gitignore','.env.example','Start-Local-Hub.cmd','README.md','build/preview.html']}
for folder in ['cmd','internal','deploy']:
    for f in (root / folder).rglob('*'):
        if (root / 'deploy/hub/data') in f.parents:
            continue
        if f.is_file() and (f.suffix in ['.go','.js','.html','.css','.svg','.cmd','.txt','.sh','.service','.ps1','.py'] or f.name=='.keep' or f.parent==root/'deploy/hub' and f.name in ('compose.yaml','.env.example','Dockerfile')):
            key=f.relative_to(root).as_posix()
            source[key]=read(key)
source['LICENSE'] = license_text
package('Source',source)

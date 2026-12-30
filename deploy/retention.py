#!/usr/bin/env python3
"""Release retention on Linux. Default is a read-only plan; never connects to MySQL."""
import argparse
import collections
import fcntl
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import sys
import syslog
import subprocess
import tarfile
import time

PRODUCTION = Path('/root/ecommerce_ai')
GIB = 1024 ** 3
DAY = 86400
BACKUPS, RELEASES, FRONTENDS = 3, 5, 5
LOG_BYTES, CACHE_BYTES = 2 * GIB, 4 * GIB
VERSION = r'v[0-9]+\.[0-9]+'
STAMP = r'[0-9]{8}T[0-9]{6}Z'
DUMP = re.compile(rf'{STAMP}_{VERSION}_([A-Za-z0-9_-]+)\.sql\.gz')
SITES = {'yongbo.cloud': ('main-ops', 'index.html'),
         'assets.yongbo.cloud': ('asset-workbench', 'asset.html')}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def plain(path):
    return path.is_file() and path.resolve() == path and path.stat().st_nlink == 1


def directory(path):
    return path.is_dir() and path.resolve() == path and not path.is_mount()


def identity(path):
    s = path.lstat()
    return dict(file=str(path), bytes=s.st_size, dev=s.st_dev, ino=s.st_ino,
                mtime_ns=s.st_mtime_ns, ctime_ns=s.st_ctime_ns)


def atomic(path, text):
    temp = path.with_name(path.name + '.tmp.' + str(os.getpid()))
    with temp.open('x') as out:
        out.write(text)
        out.flush()
        os.fsync(out.fileno())
    temp.replace(path)


def disk():
    usage = shutil.disk_usage('/')
    return dict(free=usage.free, used=usage.used,
                percent=round(100 * usage.used / (usage.used + usage.free), 2))


def active_paths():
    paths = set()
    for proc in Path('/proc').glob('[0-9]*'):
        try:
            for link in (proc/'exe', proc/'cwd', *(proc/'fd').glob('*')):
                try:
                    paths.add(os.readlink(link))
                except (FileNotFoundError, ProcessLookupError):
                    pass
            with (proc/'maps').open(errors='replace') as maps:
                for line in maps:
                    if '/' in line:
                        paths.add('/' + line.split('/', 1)[1].strip())
        except (FileNotFoundError, ProcessLookupError, PermissionError):
            continue
    return paths


def fingerprint(path):
    """Reject links, mounts, hardlinks and special files, including nested ones."""
    if plain(path):
        return [identity(path)]
    require(directory(path), f'unsafe path: {path}')
    items = [identity(path)]
    for parent, dirs, files in os.walk(path, onerror=raise_error):
        for name in sorted(dirs + files):
            p = Path(parent) / name
            attrs = p.lstat()
            if stat.S_ISDIR(attrs.st_mode):
                require(not p.is_mount(), f'nested mount: {p}')
            else:
                require(stat.S_ISREG(attrs.st_mode) and attrs.st_nlink == 1, f'unsafe entry: {p}')
            items.append(identity(p))
    return sorted(items, key=lambda item: item['file'])


def raise_error(error):
    raise error


def inspect_dump(path):
    """Read the compressed stream once. gzip also verifies the footer and CRC."""
    digest = hashlib.sha256()

    class Reader:
        def read(self, n=-1):
            data = source.read(n)
            digest.update(data)
            return data

    before = identity(path)
    size = tables = 0
    header = tail = b''
    with path.open('rb', buffering=1024*1024) as source, gzip.GzipFile(fileobj=Reader()) as stream:
        while block := stream.read(1024*1024):
            if not header:
                header = block[:4096]
            tables += block.count(b'CREATE TABLE ')
            size += len(block)
            tail = (tail + block)[-8192:]
    require(identity(path) == before, f'backup changed during verification: {path}')
    require(b'MySQL dump' in header and tables and b'Dump completed on' in tail,
            f'incomplete dump: {path}')
    return dict(sha256=digest.hexdigest(), verified=int(time.time()), uncompressed=size, tables=tables)


def check_archive(archive, folder):
    """Only discard unpacked staging trees if every file matches the retained tarball."""
    names = set()
    with tarfile.open(archive, 'r|gz') as bundle:
        for entry in bundle:
            if entry.isdir():
                continue
            if not entry.isfile() or not entry.name.startswith(folder.name + '/'):
                return False
            rel = entry.name.split('/', 1)[1]
            f = folder / rel
            if '..' in Path(rel).parts or not f.is_relative_to(folder) or not plain(f):
                return False
            if rel in names or f.stat().st_size != entry.size:
                return False
            names.add(rel)
            data = bundle.extractfile(entry)
            with f.open('rb') as local:
                while buf := data.read(1024*1024):
                    if buf != local.read(len(buf)):
                        return False
    return 'PACKAGE_INFO.json' in names and names == {
        str(f.relative_to(folder)) for f in folder.rglob('*') if f.is_file()}


class Retention:
    def __init__(self, root, apply):
        self.root = root
        self.apply = apply
        self.web = Path('/var/www') if root == PRODUCTION else root/'www'
        self.state = root/'ops/retention'
        self.dumps = root/'backups/production-release'
        self.now = int(time.time())
        self.plan = []
        self.protected = set()
        self.summary = collections.Counter()
        self.warnings = []
        self.before = disk()
        self.busy = active_paths()
        holds = self.state/'holds.json'
        if os.path.lexists(holds):
            require(plain(holds), 'unsafe hold list')
            for entry in json.loads(holds.read_text()):
                require(entry['reason'].strip() and entry['path'].startswith('/'), 'invalid hold')
                if self.now < entry['expires_unix']:
                    self.protected.add(Path(entry['path']))

    def event(self, action, **fields):
        line = json.dumps(dict(time=int(time.time()), action=action, **fields), ensure_ascii=False)
        if self.apply:
            history = self.state/'history'
            history.mkdir(exist_ok=True)
            require(directory(history), 'invalid history directory')
            log = history / time.strftime('%Y-%m.jsonl', time.gmtime())
            with os.fdopen(os.open(log, os.O_CREAT | os.O_APPEND | os.O_WRONLY | os.O_NOFOLLOW, 0o600), 'a') as fp:
                fp.write(line + '\n')
        if self.apply and self.root == PRODUCTION and action in ('failed', 'warning', 'capacity'):
            syslog.syslog(syslog.LOG_WARNING, 'ecommerce-retention ' + line)
        if action not in ('planned', 'deleted') or not self.apply:
            print(line, flush=True)

    def warn(self, msg):
        self.warnings.append(msg)
        self.event('warning', message=msg)

    def keep(self, path):
        self.protected.add(path)
        self.event('keep', path=str(path))

    def queue(self, kind, path, proof=None):
        if path in self.protected:
            self.event('protected', path=str(path))
            return
        if any(x == str(path) or x.startswith(str(path) + '/') for x in self.busy):
            self.warn('in use: ' + str(path))
            return
        entries = fingerprint(path)
        if any(Path(x['file']) in self.protected for x in entries):
            self.warn('protected entry: ' + str(path))
            return
        self.plan.append((kind, path, entries, identity(proof) if proof else None))

    def execute(self):
        # Finish every inventory and validation step before deleting the first file.
        for kind, path, entries, proof in self.plan:
            self.event('planned', kind=kind, path=str(path), bytes=sum(x['bytes'] for x in entries))
        if not self.apply:
            return
        busy = active_paths()
        for kind, path, entries, proof in self.plan:
            require(path not in self.protected and entries == fingerprint(path), f'changed: {path}')
            if proof:
                require(identity(Path(proof['file'])) == proof, 'retained archive changed')
            require(not any(x == str(path) or x.startswith(str(path) + '/') for x in busy), f'in use: {path}')
            if kind == 'release':
                require((self.root/'current').resolve() != path, 'release became active')
            if path.is_dir():
                require(shutil.rmtree.avoids_symlink_attacks, 'safe rmtree unavailable')
                shutil.rmtree(path)
            else:
                path.unlink()
            self.summary[kind] += 1
            self.event('deleted', kind=kind, path=str(path))

    def receipt(self, path):
        return self.state/(path.name + '.verified.json')

    def verify(self, path):
        side = Path(str(path) + '.sha256')
        require(plain(path) and plain(side), f'missing or unsafe backup pair: {path}')
        digest, name = side.read_text().split()
        require(name == str(path) and re.fullmatch('[0-9a-f]{64}', digest), f'bad checksum metadata: {path}')
        cache = self.receipt(path)
        stamp = identity(path)
        if plain(cache):
            record = json.loads(cache.read_text())
            # The stream check may have finished minutes after this run started.
            age = int(time.time()) - record['verified']
            if (all(record.get(k) == v for k, v in stamp.items()) and record.get('sha256') == digest
                    and 0 <= age < 7 * DAY):
                return
        checked = inspect_dump(path)
        require(checked['sha256'] == digest, f'checksum mismatch: {path}')
        if self.apply:
            atomic(cache, json.dumps(dict(stamp, **checked)))

    def seal(self, name):
        require(self.apply and DUMP.fullmatch(name), 'invalid backup name')
        path = self.dumps/name
        tmp = Path(str(path) + '.partial')
        side = Path(str(path) + '.sha256')
        require(directory(self.dumps) and plain(tmp) and not os.path.lexists(path)
                and not os.path.lexists(side), 'unsafe backup destination')
        checked = inspect_dump(tmp)
        tmp.rename(path)
        atomic(side, checked['sha256'] + '  ' + str(path) + '\n')
        atomic(self.receipt(path), json.dumps(dict(identity(path), **checked)))
        self.event('verified', path=str(path), sha256=checked['sha256'], bytes=path.stat().st_size)

    def backups(self):
        groups = collections.defaultdict(list)
        for path in self.dumps.glob('*'):
            m = DUMP.fullmatch(path.name)
            if m and (self.root != PRODUCTION or m[1] == 'jst_erp'):
                groups[m[1]].append(path)
            elif (path.name.endswith('.partial') and DUMP.fullmatch(path.name[:-8]) and
                  (self.root != PRODUCTION or path.name.endswith('_jst_erp.sql.gz.partial'))):
                if plain(path) and path.stat().st_mtime < self.now - DAY:
                    self.queue('stale-partial', path)
                else:
                    raise ValueError('backup in progress or unsafe partial')
        require(self.root != PRODUCTION or 'jst_erp' in groups, 'no production backups found')
        for db, files in groups.items():
            files.sort(reverse=True)
            for path in files[:BACKUPS]:
                self.verify(path)
                self.keep(path)
            if len(files) < BACKUPS:
                self.warn(f'{db}: only {len(files)} full backups')
            for path in files[BACKUPS:]:
                side = Path(str(path) + '.sha256')
                if path in self.protected or side in self.protected:
                    self.warn(f'backup hold: {path.name}')
                    continue
                require(plain(path) and plain(side) and side.read_text().split()[1:] == [str(path)],
                        f'unpaired backup: {path}')
                if str(path) in self.busy or str(side) in self.busy:
                    self.warn(f'backup in use: {path}')
                    continue
                self.queue('backup', path)
                self.queue('checksum', side)
                if plain(self.receipt(path)):
                    self.queue('receipt', self.receipt(path))

    def releases(self, previous):
        folder = self.root/'releases'
        paths = sorted([p for p in folder.glob('v*') if re.fullmatch(VERSION, p.name)],
                       key=lambda p: tuple(map(int, p.name[1:].split('.'))), reverse=True)
        if not paths:
            require(self.root != PRODUCTION, 'no managed releases found')
            return
        live = (self.root/'current').resolve()
        require(live in paths, 'current must point to a managed release')
        for p in paths:
            manifest = p/'PACKAGE_INFO.json'
            require(directory(p) and plain(manifest) and json.loads(manifest.read_text())['version'] == p.name
                    and all(plain(p/f) and os.access(p/f, os.X_OK) for f in ('ecommerce-api', 'erp_bridge')),
                    f'bad release: {p}')
        for p in paths[:RELEASES]:
            self.keep(p)
        if live not in self.protected:
            self.keep(live)
        if previous and Path(previous) in paths and Path(previous) not in self.protected:
            self.keep(Path(previous))
        for p in paths[RELEASES:]:
            self.queue('release', p)

    def frontends(self):
        folder = self.web/'backups'
        for host, (app, entry) in SITES.items():
            backups = []
            for d in folder.glob(host + '_*'):
                if not re.fullmatch(re.escape(host) + '_' + STAMP, d.name):
                    continue
                manifest = d/'static-artifact-manifest.json'
                require(directory(d) and plain(manifest) and plain(d/entry) and directory(d/'assets'),
                        f'incomplete frontend rollback: {d}')
                m = json.loads(manifest.read_text())
                require((m['app'], m['entry'], m['targetHost']) == (app, entry, host)
                        and m.get('gitCommit'), f'unexpected frontend identity: {d}')
                backups.append(d)
            backups.sort(reverse=True)
            require(self.root != PRODUCTION or backups, f'no rollbacks for {host}')
            for p in backups[:FRONTENDS]:
                assets = re.findall(r'(?:src|href)="(/assets/[^"]+)"', (p/entry).read_text())
                require(assets and all(plain(p/name[1:]) and (p/name[1:]).stat().st_size
                                       for name in assets), f'missing frontend assets: {p}')
                self.keep(p)
            for p in backups[FRONTENDS:]:
                self.queue('frontend', p)

    def staging(self, finished=None):
        # Only deployment unpack trees. Never recursively purge an incoming job
        # directory: it can also hold reconciliation evidence or operator files.
        folder = self.root/'incoming'
        archives = list(folder.glob('*.tar.gz')) + list(folder.glob('*/*.tar.gz'))
        if finished:
            require(re.fullmatch(VERSION, finished), 'invalid completed version')
            archives = [folder/f'ecommerce-ai-{finished}-linux-amd64.tar.gz']
        for archive in archives:
            if not re.fullmatch(rf'ecommerce-ai-{VERSION}-linux-amd64\.tar\.gz', archive.name):
                continue
            path = archive.with_name(archive.name[:-7])
            if not plain(archive) or not directory(path):
                continue
            if not finished and max(path.stat().st_ctime, archive.stat().st_ctime) > self.now - 3600:
                continue
            snapshot = fingerprint(path)
            if check_archive(archive, path) and snapshot == fingerprint(path):
                self.queue('unpacked', path, archive)
            else:
                self.warn(f'unpacked files differ from archive: {path}')

        if finished:
            return
        for f in folder.glob('.*.partial'):
            if (re.fullmatch(rf'\.ecommerce-ai-{VERSION}-linux-amd64\.tar\.gz\.[0-9-]+\.partial', f.name)
                    and plain(f) and f.stat().st_mtime < self.now - DAY):
                self.queue('failed-upload', f)
        # Retain archives for the rollback set. Older transfer copies are
        # disposable only in the top-level spool, never in evidence folders.
        for archive in folder.glob('*.tar.gz'):
            match = re.fullmatch(rf'ecommerce-ai-({VERSION})-linux-amd64\.tar\.gz', archive.name)
            if not match or not plain(archive) or archive.stat().st_ctime > self.now - 3*DAY:
                continue
            if (self.root/'releases'/match[1]).exists() or (folder/archive.name[:-7]).exists():
                continue
            if not Path(str(archive)+'.sha256').exists():
                self.queue('old-transfer', archive)

        temp = Path('/tmp') if self.root == PRODUCTION else self.root/'tmp'
        for host in SITES:
            for stage in temp.glob(host + '_dist_*'):
                if not re.fullmatch(re.escape(host) + '_dist_' + STAMP, stage.name):
                    continue
                if not directory(stage) or stage.stat().st_ctime > self.now - DAY:
                    continue
                manifest = stage/'static-artifact-manifest.json'
                if not plain(manifest) or manifest.stat().st_size > 65536:
                    continue
                for copy in [self.web/host, *(self.web/'backups').glob(host + '_*')]:
                    saved = copy/'static-artifact-manifest.json'
                    if not plain(saved) or saved.read_bytes() != manifest.read_bytes():
                        continue
                    entries = fingerprint(stage)
                    if all(plain(copy/f.relative_to(stage)) and
                           f.read_bytes() == (copy/f.relative_to(stage)).read_bytes()
                           for f in stage.rglob('*') if f.is_file()) and entries == fingerprint(stage):
                        self.queue('web-stage', stage, saved)
                        break

    def logs_and_cache(self):
        # Only ordinary rotated service stdout; never touch DB logs, incident
        # logs, active logs, or nonstandard archives.
        files = []
        for f in (self.root/'logs').glob('*.gz'):
            if re.fullmatch(rf'(ecommerce-api|erp_bridge|erp_sync)-{STAMP}\.log-[0-9]{{8}}\.gz', f.name) and plain(f):
                files.append(f)
        used = 0
        for path in sorted(files, key=lambda f: f.stat().st_mtime, reverse=True):
            used += path.stat().st_size
            age = self.now - path.stat().st_mtime
            if age > 14*DAY or (age > DAY and used > LOG_BYTES):
                self.queue('rotated-log', path)

        cache = Path('/root/.cache/go-build') if self.root == PRODUCTION else self.root/'go-build'
        if not directory(cache) or not plain(cache/'README'):
            return
        if any(p.startswith(str(cache) + '/') for p in self.busy):
            return
        for comm in Path('/proc').glob('[0-9]*/comm'):
            try:
                if comm.read_text(errors='ignore').strip() in ('go', 'link', 'compile', 'Runner.Worker'):
                    return
            except (FileNotFoundError, ProcessLookupError, PermissionError):
                pass
        files = [f for f in cache.glob('??/*') if re.fullmatch('[0-9a-f]{64}-[ad]', f.name)
                 and f.parent.name == f.name[:2] and plain(f)]
        used = sum(f.stat().st_size for f in files)
        for f in sorted(files, key=lambda x: x.stat().st_mtime):
            if used <= CACHE_BYTES or self.now - f.stat().st_mtime < 3*DAY:
                break
            self.queue('go-cache', f)
            used -= f.stat().st_size

    def snapshot(self):
        # Collect byte counts only. No MySQL connection or table inspection.
        dirs = [self.dumps, self.root/'releases', self.root/'incoming', self.root/'logs',
                self.root/'mysql_data', self.web/'backups']
        if self.root == PRODUCTION:
            dirs.extend([Path('/root/.cache/go-build'), Path('/var/log')])
        sizes = {}
        for path in dirs:
            if directory(path):
                size = subprocess.check_output(['du','-sx','-B1','--',str(path)], text=True)
                sizes[str(path)] = int(size.split()[0])
        record = dict(time=self.now, disk=disk(), sizes=sizes)
        self.event('snapshot', disk=record['disk'], sizes=sizes)
        if not self.apply:
            return
        prior = self.state/'last-snapshot.json'
        if plain(prior):
            old = json.loads(prior.read_text())
            delta = record['disk']['used'] - old['disk']['used']
            if delta >= 5*GIB:
                self.event('warning', message='disk growth over 5 GiB since last daily run',
                           bytes=delta, deltas={p:n-old['sizes'].get(p,n) for p,n in sizes.items()})
        atomic(prior, json.dumps(record))

    def preflight(self, frontend=False):
        largest = max((p.stat().st_size for p in self.dumps.glob('*.sql.gz') if plain(p)), default=0)
        # Allow for both the new dump and temporary package/build space.
        reserve = (128 << 20) if frontend else max(GIB, largest * 5 // 4) + GIB
        require(self.before['percent'] <= 94 and self.before['free'] >= 10*GIB + reserve,
                f'insufficient deployment headroom: reserve {reserve} plus 10 GiB free')

    def run(self, scope, previous, seal, finished=None):
        if self.apply:
            require(not self.state.is_symlink(), 'unsafe state directory')
            require(not self.state.parent.is_symlink(), 'unsafe ops directory')
            self.state.mkdir(mode=0o700, parents=True, exist_ok=True)
            require(directory(self.state), 'unsafe state directory')
        self.event('start', scope=scope, apply=self.apply, disk=self.before)
        if scope in ('preflight', 'preflight-web') and self.before['percent'] >= 90:
            self.event('capacity', level='critical', disk=self.before)
        if scope == 'all':
            self.snapshot()
        if scope in ('preflight', 'preflight-web'):
            self.preflight(scope == 'preflight-web')
            self.event('preflight-ok', scope=scope, disk=disk())
            return
        if seal:
            require(scope == 'backups', 'seal only available during backup')
            self.seal(seal)
        if scope in ('all', 'backups'):
            self.backups()
        if scope in ('all', 'releases'):
            self.releases(previous)
        if scope in ('all', 'staging'):
            self.staging(finished)
        if scope in ('all', 'web'):
            self.frontends()
        if scope in ('all', 'logs'):
            self.logs_and_cache()
        self.execute()
        after = disk()
        self.event('complete', scope=scope, candidates=len(self.plan), removed=self.summary,
                   warnings=len(self.warnings), disk=after, free_delta=after['free']-self.before['free'])
        if after['percent'] >= 80:
            self.event('capacity', level='critical' if after['percent'] >= 90 else
                       'warning' if after['percent'] >= 85 else 'watch', disk=after)


def main():
    os.umask(0o077)
    parser = argparse.ArgumentParser()
    parser.add_argument('--base-dir', type=Path, default=PRODUCTION)
    parser.add_argument('--scope', choices=['all','backups','releases','web','staging','logs',
                                            'preflight','preflight-web'], default='all')
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--apply', action='store_true')
    mode.add_argument('--dry-run', action='store_true')
    parser.add_argument('--previous')
    parser.add_argument('--seal')
    parser.add_argument('--finished-version')
    args = parser.parse_args()
    root = args.base_dir.absolute()
    require(directory(root) and root != Path('/'), 'unsafe base directory')
    lock = root/'run/ops-retention.lock'
    require(directory(lock.parent), 'missing or unsafe run directory')
    # A shell deployment already holds this same open file description on fd 9.
    require(not lock.is_symlink(), 'unsafe lock')
    if Path('/proc/self/fd/9').resolve() == lock:
        fd = 9
    else:
        fd = os.open(lock, os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW, 0o600)
    fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
    job = Retention(root, args.apply)
    try:
        job.run(args.scope, args.previous, args.seal, args.finished_version)
    except Exception as exc:
        if directory(job.state):
            job.event('failed', scope=args.scope, message=str(exc))
        raise


if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, EOFError, KeyError, tarfile.TarError) as exc:
        sys.exit(f'[retention] ERROR: {exc}')

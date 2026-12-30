#!/usr/bin/env python3
import contextlib
import fcntl
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import time
import unittest
from unittest.mock import patch

DEPLOY = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(DEPLOY))
import retention as policy

DUMP = b'-- MySQL dump\nCREATE TABLE demo (id int);\n-- Dump completed on 2026-12-30\n'


class RetentionTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.base = Path(tmp.name).resolve()
        self.dumps = self.base/'backups/production-release'
        for p in (self.dumps, self.base/'run', self.base/'shared'):
            p.mkdir(parents=True)
        self.unknown = self.base/'backups/keep-me'
        self.unknown.write_text('not a release')
        self.mysql = self.base/'mysql_data/jst_erp'
        self.mysql.mkdir(parents=True)
        (self.mysql/'table.ibd').write_bytes(b'do not touch')

    def tearDown(self):
        self.assertEqual(self.unknown.read_text(), 'not a release')
        self.assertEqual((self.mysql/'table.ibd').read_bytes(), b'do not touch')

    def backup(self, i):
        f = self.dumps/f'202612{i:02d}T120000Z_v1.{i}_jst_erp.sql.gz'
        f.write_bytes(gzip.compress(DUMP))
        Path(str(f)+'.sha256').write_text(f'{hashlib.sha256(f.read_bytes()).hexdigest()}  {f}\n')
        return f

    def run_job(self, scope='all', apply=True):
        with contextlib.redirect_stdout(io.StringIO()):
            job = policy.Retention(self.base, apply)
            job.run(scope, None, None)
            return job

    def test_nested_backups_plan_apply_and_repeat(self):
        files = [self.backup(i) for i in range(1,9)]
        self.assertEqual(len(self.run_job(apply=False).plan), 10)
        self.assertTrue(all(p.exists() for p in files))
        self.assertEqual(self.run_job().summary['backup'], 5)
        self.assertEqual(sorted(self.dumps.glob('*.sql.gz')), files[-3:])
        self.assertEqual(len(list(self.dumps.glob('*.sha256'))), 3)
        self.assertFalse(self.run_job().plan)

    def test_large_dump_is_only_streamed_once_across_a_clock_tick(self):
        name = '20261230T120000Z_v1.123_jst_erp.sql.gz'
        (self.dumps/(name+'.partial')).write_bytes(gzip.compress(DUMP))
        job = policy.Retention(self.base, True)
        with contextlib.redirect_stdout(io.StringIO()), \
                patch.object(policy.time, 'time', return_value=job.now+75), \
                patch.object(policy, 'inspect_dump', wraps=policy.inspect_dump) as verify:
            job.run('backups', None, name)
            self.assertEqual(verify.call_count, 1)
        with patch.object(policy.time, 'time', return_value=job.now+8*policy.DAY), \
                patch.object(policy, 'inspect_dump', wraps=policy.inspect_dump) as verify:
            self.run_job('backups')
            self.assertEqual(verify.call_count, 1)

    def test_corrupt_retained_copy_stops_pruning_even_with_cached_receipt(self):
        files = [self.backup(i) for i in range(1,4)]
        self.run_job()
        self.backup(4)
        files[-1].write_bytes(gzip.compress(DUMP+b'changed'))
        with self.assertRaises(ValueError):
            self.run_job()
        self.assertTrue(all(f.exists() for f in files))

    def test_truncated_backup_and_symlink_fail_closed(self):
        files = [self.backup(i) for i in range(1,5)]
        files[-1].write_bytes(gzip.compress(DUMP)[:-3])
        with self.assertRaises(EOFError):
            self.run_job()
        files[-1].unlink()
        files[-1].symlink_to(self.unknown)
        with self.assertRaises(ValueError):
            self.run_job()
        self.assertTrue(files[0].exists())

    def test_open_file_and_partial_guard(self):
        old = self.backup(1)
        for i in range(2,5):
            self.backup(i)
        partial = Path(str(old)+'.partial')
        partial.write_bytes(b'incomplete')
        with self.assertRaises(ValueError):
            self.run_job()
        os.utime(partial,(1,1))
        with old.open('rb'), partial.open('rb'):
            self.run_job()
            self.assertTrue(old.exists() and partial.exists())
        self.run_job()
        self.assertFalse(old.exists() or partial.exists())

    def test_release_order_current_process_and_links(self):
        releases = self.base/'releases'
        for i in [1,2,4,6,7,9,10,11]:
            p = releases/f'v1.{i}'
            p.mkdir(parents=True)
            (p/'PACKAGE_INFO.json').write_text(json.dumps({'version':p.name}))
            for name in ['ecommerce-api','erp_bridge']:
                (p/name).write_bytes(b'fixture')
                (p/name).chmod(0o700)
        (self.base/'current').symlink_to(releases/'v1.1')
        link = releases/'v1.4/data'
        link.symlink_to(self.mysql)
        with self.assertRaises(ValueError):
            self.run_job('releases')
        link.unlink()
        with (releases/'v1.2/ecommerce-api').open('rb'):
            self.run_job('releases')
        self.assertTrue((releases/'v1.2').exists())
        self.assertFalse((releases/'v1.4').exists())
        self.assertTrue((releases/'v1.1').exists())
        (self.base/'current').unlink()
        (self.base/'current').symlink_to(releases/'v1.11')
        self.run_job('releases')
        self.assertEqual(sorted(p.name for p in releases.iterdir()),['v1.10','v1.11','v1.6','v1.7','v1.9'])

    def test_frontend_separate_hosts(self):
        root = self.base/'www/backups'
        for host,(app,entry) in policy.SITES.items():
            for i in range(1,8):
                d = root/f'{host}_2026120{i}T000000Z'
                (d/'assets').mkdir(parents=True)
                (d/entry).write_text('<script src="/assets/app.js"></script>')
                (d/'assets/app.js').write_text('test')
                (d/'static-artifact-manifest.json').write_text(json.dumps(
                    dict(app=app,entry=entry,targetHost=host,gitCommit='a'*40)))
        self.run_job('web')
        for host in policy.SITES:
            self.assertEqual(len(list(root.glob(host+'_*'))),5)

    def test_expiring_hold_preserves_both_files(self):
        oldest = self.backup(1)
        for i in range(2,5):
            self.backup(i)
        state = self.base/'ops/retention'
        state.mkdir(parents=True)
        hold = dict(path=str(oldest),reason='fixture',expires_unix=int(time.time())+120)
        (state/'holds.json').write_text(json.dumps([hold]))
        self.run_job()
        self.assertTrue(oldest.exists() and Path(str(oldest)+'.sha256').exists())
        hold['expires_unix'] = 1
        (state/'holds.json').write_text(json.dumps([hold]))
        self.run_job()
        self.assertFalse(oldest.exists())

    def test_archive_match_required(self):
        d = self.base/'incoming/ecommerce-ai-v1.3-linux-amd64'
        d.mkdir(parents=True)
        f = d/'PACKAGE_INFO.json'
        f.write_bytes(b'fixture')
        archive = d.parent/(d.name+'.tar.gz')
        with tarfile.open(archive,'w:gz') as tar:
            tar.add(d,arcname=d.name)
        with patch.object(policy.time,'time',return_value=time.time()+4000):
            f.write_bytes(b'changed')
            self.run_job('staging')
            self.assertTrue(d.exists())
            f.write_bytes(b'fixture')
            self.run_job('staging')
            self.assertFalse(d.exists())
            self.assertTrue(archive.exists())

    def test_log_scope(self):
        logs = self.base/'logs'
        logs.mkdir()
        for name in ['erp_bridge-20261123T000000Z.log-20261126.gz','erp_bridge.log','audit.log-20261126.gz']:
            f = logs/name
            f.write_bytes(b'fixture')
            os.utime(f,(1,1))
        self.run_job('logs')
        self.assertEqual(sorted(p.name for p in logs.iterdir()),['audit.log-20261126.gz','erp_bridge.log'])

    def test_busy_lock_and_space_gate(self):
        with (self.base/'run/ops-retention.lock').open('w') as handle:
            fcntl.flock(handle, fcntl.LOCK_EX)
            cmd = ['python3','-B',str(DEPLOY/'retention.py'),'--base-dir',str(self.base),'--apply']
            self.assertNotEqual(subprocess.run(cmd,capture_output=True).returncode,0)
        with patch.object(policy, 'disk', return_value={'percent':95,'free':8*policy.GIB}):
            with self.assertRaises(ValueError):
                self.run_job('preflight')

    def test_release_rejects_count_bypass_and_serializes_with_backup(self):
        root = self.base/'package'
        root.mkdir()
        cmd = ['bash',str(DEPLOY/'remote-deploy.sh'),'--package-root',str(root),
               '--remote-base-dir',str(self.base),'--version','v4.2']
        for value in ('0','10000'):
            result = subprocess.run(cmd+['--keep-releases',value], capture_output=True)
            self.assertIn(b'fixed at 5', result.stderr)
        with (self.base/'run/ops-retention.lock').open('w') as handle:
            fcntl.flock(handle, fcntl.LOCK_EX)
            result = subprocess.run(cmd, capture_output=True)
            self.assertIn(b'job is active', result.stderr)
        self.assertFalse((self.base/'releases/v4.2').exists())

    def test_backup_failure_aborts_before_migration(self):
        import shutil
        root = self.base/'package'
        shutil.copytree(DEPLOY,root/'deploy')
        for name in ['ecommerce-api','erp_bridge','search_reindex']:
            shutil.copy('/bin/true',root/name)
        for path in ['main.env','bridge.env']:
            (self.base/'shared'/path).write_text('PORT=8080\nDB_USER=fixture\nDB_NAME=fixture\nDB_HOST=unused\n')
        fake = self.base/'mysqldump'
        fake.write_text('#!/bin/sh\necho fixture-backup-failure >&2\nexit 13\n')
        fake.chmod(0o700)
        sentinel = self.base/'migration-started'
        (root/'deploy/run-pending-migrations.sh').write_text(f'#!/bin/sh\ntouch "{sentinel}"\n')
        result = subprocess.run(['bash',str(root/'deploy/remote-deploy.sh'),'--start-services',
            '--package-root',str(root),'--remote-base-dir',str(self.base),'--version','v4.2'],
            env=dict(os.environ,PATH=str(self.base)+':'+os.environ['PATH']), capture_output=True)
        self.assertIn(b'fixture-backup-failure', result.stderr)
        self.assertNotEqual(result.returncode,0)
        self.assertFalse(sentinel.exists())
        self.assertFalse((self.base/'current').exists())
        self.assertFalse(list(self.dumps.glob('*')))

    def test_frontend_publish_rolls_back_both_roots_on_failed_probe(self):
        commit = 'b' * 40
        dist = self.base/'dist'
        live = self.base/'www'
        for host,(app,entry) in policy.SITES.items():
            (live/host).mkdir(parents=True)
            (live/host/entry).write_text('original')
            d = dist/host
            (d/'assets').mkdir(parents=True)
            (d/'assets/asset-fixture.js').write_text('test')
            (d/entry).write_text('<div id="app"></div>' if app == 'main-ops' else
                                 '<div id="asset-workbench-app"><script src="/assets/asset-fixture.js"></script></div>')
            (d/'static-artifact-manifest.json').write_text(json.dumps(dict(
                schema=1,app=app,entry=entry,targetHost=host,targetWebRoot='/var/www/'+host,
                gitCommit=commit,builtAt='2026-12-30T01:01:00Z',
                buildCommand='npm run build:' + ('prod' if app=='main-ops' else 'asset'))))
        fake = self.base/'curl'
        fake.write_text('#!/bin/sh\necho 500\n')
        fake.chmod(0o700)
        cmd = ['bash',str(DEPLOY/'publish-front-on-host.sh'),'--expected-commit',commit,
               '--main-dist',str(dist/'yongbo.cloud'),'--asset-dist',str(dist/'assets.yongbo.cloud'),
               '--main-web-root',str(live/'yongbo.cloud'),'--asset-web-root',str(live/'assets.yongbo.cloud'),
               '--backup-parent',str(live/'backups'),'--skip-nginx-reload']
        result = subprocess.run(cmd,env=dict(os.environ,PATH=str(self.base)+':'+os.environ['PATH']),capture_output=True)
        self.assertNotEqual(result.returncode,0)
        self.assertIn(b'main-ops probe returned HTTP 500',result.stderr)
        for host,(_,entry) in policy.SITES.items():
            self.assertEqual((live/host/entry).read_text(),'original')

    def test_dump_tool_failure_and_success(self):
        files = [self.backup(i) for i in range(1,4)]
        (self.base/'shared/main.env').write_text('DB_HOST=unused\nDB_USER=unused\nDB_NAME=jst_erp\n')
        fake = self.base/'mysqldump'
        fake.touch(mode=0o700)
        env = dict(os.environ,PATH=str(self.base)+':'+os.environ['PATH'])
        cmd = ['bash',str(DEPLOY/'backup-production-db.sh'),'--base-dir',str(self.base),'--version','v1.100']
        fake.write_text('#!/bin/sh\nexit 13\n')
        for args in [[],['--keep','10000'],['--keep','10']]:
            r = subprocess.run(cmd+args,env=env,capture_output=True)
            self.assertNotEqual(r.returncode,0)
            self.assertTrue(all(f.exists() for f in files))
        fake.write_text("#!/bin/sh\ncat <<'EOF'\n"+DUMP.decode()+"EOF\n")
        r = subprocess.run(cmd,env=env,capture_output=True)
        self.assertEqual(r.returncode,0,r.stderr)
        self.assertEqual(len(list(self.dumps.glob('*.sql.gz'))),3)
        self.assertFalse(list(self.dumps.glob('*.partial')))


if __name__ == '__main__':
    unittest.main()

#!/usr/bin/env python3
"""Create scoped service credentials after migration 152. Only run on the main ECS."""
from pathlib import Path
import os
import base64
import tempfile
import re
import secrets
import subprocess
import sys

directory=Path('/etc/yongbo-oa-live')
tables=['oa_office_templates','oa_office_template_versions','oa_office_delegates','oa_office_finance_actions','oa_office_documents','oa_office_files','oa_office_people','oa_office_notifications','oa_office_imports','oa_order_feedback','oa_order_task_links']
reader={
    'auth_permissions':'code,enabled',
    'users': 'id,display_name,mobile,email,avatar_url,employee_no,department_id,team_id,department,team,status,employment_type,is_config_super_admin',
    'tasks': 'id,task_no,product_name_snapshot,task_status,current_handler_id,designer_id',
    'user_roles':'user_id,role',
    'org_departments':'id,name,enabled', 'org_teams':'id,name,department_id,enabled',
    'auth_roles':'id,code,archived_at', 'auth_user_role_assignments':'id,user_id,role_id,scope_mode',
    'auth_role_permissions':'role_id,permission_code', 'auth_org_role_policies':'id,role_id,subject_type,subject_id,enabled,scope_mode',
    'auth_assignment_scope_subjects':'assignment_id,subject_id,subject_type',
}
def workflow_grants(sql,database,peer):
    version=sql("SELECT VERSION()")
    number=re.match(r'(\d+)\.(\d+)\.(\d+)',version)
    if not number or tuple(map(int,number.groups())) < (8,0,22):
        raise RuntimeError('OA append-only task auditing requires MySQL 8.0.22 or later')
    source=f"'oa_formal_reader'@'{peer}'"
    writer=f"'oa_formal_extension'@'{peer}'"
    for principal in ('oa_formal_reader','oa_formal_extension'):
        if sql(f"SELECT COUNT(*) FROM mysql.user WHERE user='{principal}' AND host='{peer}'")!='1':
            raise RuntimeError('Existing OA service account expected')
    sql(f"GRANT SELECT (mobile) ON `{database}`.`users` TO {source}")
    grants={
        'tasks':'SELECT (id, task_status), UPDATE (task_status)',
        'task_event_logs':'SELECT (task_id, sequence), INSERT (id, task_id, sequence, event_type, operator_id, payload, created_at)',
        'task_event_sequences':'SELECT (task_id, last_sequence), INSERT (task_id, last_sequence), UPDATE (task_id, last_sequence)',
    }
    for table,privileges in grants.items():
        sql(f"GRANT {privileges} ON `{database}`.`{table}` TO {writer}")

def office_grants(sql, database, peer):
    writer = f"'oa_formal_extension'@'{peer}'"
    if sql(f"SELECT COUNT(*) FROM mysql.user WHERE user='oa_formal_extension' AND host='{peer}'") != '1':
        raise RuntimeError('Existing OA extension account expected')
    applied = sql("SELECT COUNT(*) FROM schema_migrations WHERE file_name IN ('154_oa_finance_document_events.sql','155_oa_person_profiles.sql') AND status IN ('applied','baseline')")
    if applied != '2':
        raise RuntimeError('OA migrations 154 and 155 must be applied first')
    grants = {
        'oa_office_document_events': 'SELECT, INSERT',
        'oa_office_person_profiles': 'SELECT, INSERT, UPDATE',
        'oa_office_org_managers': 'SELECT, INSERT, UPDATE',
        'users': 'SELECT (id,display_name,employee_no,status,department_id,team_id,department,team,employment_type,is_config_super_admin)',
        'user_roles': 'SELECT (user_id,role)',
        'org_departments': 'SELECT (id,name,enabled)',
        'org_teams': 'SELECT (id,name,enabled,department_id)',
        'auth_roles': 'SELECT (id,code,archived_at)',
        'auth_user_role_assignments': 'SELECT (user_id,role_id)',
        'auth_org_role_policies': 'SELECT (role_id,subject_type,subject_id,enabled)',
    }
    for table, privileges in grants.items():
        sql(f"GRANT {privileges} ON `{database}`.`{table}` TO {writer}")

def office_p1(sql, database, peer):
    writer = f"'oa_formal_extension'@'{peer}'"
    if sql(f"SELECT COUNT(*) FROM mysql.user WHERE user='oa_formal_extension' AND host='{peer}'") != '1':
        raise RuntimeError('Existing OA extension account expected')
    migrations = "'156_oa_finance_applications.sql','157_oa_personnel_extensions.sql','158_oa_recipient_accounts.sql'"
    if sql(f"SELECT COUNT(*) FROM schema_migrations WHERE file_name IN ({migrations}) AND status IN ('applied','baseline')") != '3':
        raise RuntimeError('OA office migrations 156 through 158 required')
    source = f"'oa_formal_reader'@'{peer}'"
    if sql(f"SELECT COUNT(*) FROM mysql.user WHERE user='oa_formal_reader' AND host='{peer}'") != '1':
        raise RuntimeError('Existing OA source account expected')
    sql(f"GRANT SELECT (email,avatar_url) ON `{database}`.`users` TO {source}")
    grants = {
        'oa_office_finance_drafts': 'SELECT, INSERT, UPDATE, DELETE',
        'oa_office_document_items': 'SELECT, INSERT, DELETE',
        'oa_office_invoice_locks': 'SELECT, INSERT, UPDATE',
        'oa_office_person_contacts': 'SELECT, INSERT, UPDATE',
        'oa_office_person_events': 'SELECT, INSERT',
        'oa_office_recipient_accounts': 'SELECT, INSERT, UPDATE',
        'oa_office_recipient_access': 'SELECT, INSERT',
    }
    for table, privileges in grants.items():
        sql(f"GRANT {privileges} ON `{database}`.`{table}` TO {writer}")

    path = directory / 'office-key.env'
    if not path.exists():
        archive_exists = sql(f"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='{database}' AND table_name='oa_employee_archives'")
        if archive_exists == '1' and sql(f"SELECT EXISTS(SELECT 1 FROM `{database}`.oa_employee_archives WHERE id_number_enc IS NOT NULL OR bank_account_enc IS NOT NULL)") != '0':
            raise RuntimeError('Restore the HR archive encryption key before continuing')
        for table in ('oa_office_finance_drafts','oa_office_recipient_accounts'):
            if sql(f"SELECT EXISTS(SELECT 1 FROM `{database}`.`{table}`)") != '0':
                raise RuntimeError('Restore the existing OA encryption key before continuing')
        with tempfile.NamedTemporaryFile(dir=directory, mode='w', delete=False) as temp:
            temp.write('OA_OFFICE_ENCRYPTION_KEY='+base64.b64encode(secrets.token_bytes(32)).decode()+'\n')
        try:
            os.link(temp.name,path)
        except FileExistsError:
            pass
        finally:
            os.unlink(temp.name)
    if not re.fullmatch(r'OA_OFFICE_ENCRYPTION_KEY=[A-Za-z0-9+/]{43}=\n?',path.read_text()):
        raise RuntimeError('Invalid OA encryption key file')
    path.chmod(0o600)

def hr_grants(sql, database, peer):
    if sql("SELECT COUNT(*) FROM schema_migrations WHERE file_name='165_oa_hr_lifecycle.sql' AND status IN ('applied','baseline')") != '1':
        raise RuntimeError('Apply HR lifecycle migration 165 first')
    source = f"'oa_formal_reader'@'{peer}'"
    writer = f"'oa_formal_extension'@'{peer}'"
    sql(f"GRANT SELECT (module) ON `{database}`.`auth_permissions` TO {source}")
    grants = {
        'oa_onboarding_cases': 'SELECT, INSERT, UPDATE',
        'oa_onboarding_approval_steps': 'SELECT, INSERT, UPDATE, DELETE',
        'oa_onboarding_checklists': 'SELECT, INSERT, UPDATE',
        'oa_employee_archives': 'SELECT, INSERT, UPDATE',
        'oa_employee_contracts': 'SELECT, INSERT, UPDATE',
        'oa_employee_compensations': 'SELECT, INSERT, UPDATE (status,end_date)',
        'oa_hr_provision_presets': 'SELECT, INSERT, UPDATE',
        'oa_hr_sensitive_views': 'INSERT',
        'oa_hr_reminder_receipts': 'INSERT',
        'oa_hr_case_numbers': 'SELECT, INSERT, UPDATE (last_number)',
        'users': ('SELECT (username,mobile), INSERT (username,employee_no,display_name,department,department_id,team,team_id,'
                  'mobile,email,password_hash,status,employment_type,must_change_password), '
                  'UPDATE (status,display_name,employee_no,department,department_id,team,team_id,mobile,email,employment_type,'
                  'password_hash,must_change_password,managed_departments_json,managed_teams_json)'),
        'user_roles': 'INSERT (user_id,role), DELETE',
        'user_sessions': 'SELECT (user_id,revoked_at), UPDATE (revoked_at)',
        'auth_permissions': 'SELECT (code,enabled,module)',
        'auth_role_permissions': 'SELECT (role_id,permission_code)',
        'auth_user_role_assignments': 'SELECT (id,user_id,role_id,scope_mode), INSERT (user_id,role_id,scope_mode,assigned_by), DELETE',
        'auth_org_role_policies': 'SELECT (role_id,subject_type,subject_id,enabled,scope_mode)',
        'auth_assignment_scope_subjects': 'SELECT (assignment_id,subject_id,subject_type)',
        'im_groups': 'SELECT (conversation_id)',
        'im_conversations': 'SELECT (id,last_seq)',
        'im_group_members': 'SELECT (user_id,conversation_id), INSERT (conversation_id,user_id,history_start_seq), UPDATE (user_id)',
        'notifications': 'INSERT (user_id,notification_type,payload)',
        'auth_policy_state': 'SELECT (singleton_id,policy_revision), UPDATE (policy_revision)',
        'auth_policy_events': 'INSERT (policy_revision,actor_id,action,target_type,target_id,reason,after_json)',
    }
    for table, privileges in grants.items():
        sql(f"GRANT {privileges} ON `{database}`.`{table}` TO {writer}")

def main():
    os.umask(0o077)
    database=os.environ['DB_NAME']
    if not re.fullmatch(r'[a-zA-Z0-9_]+',database) or database=='yongbo_oa':raise RuntimeError('Expected the official core database')
    dbhost=os.environ['DB_HOST'];port=os.environ.get('DB_PORT') or '3306'
    mysql=['mysql','--no-defaults','--protocol=tcp','-h',dbhost,'-P',port,'-u',os.environ['DB_USER'],'-Ns',database]
    def sql(statement):
        r=subprocess.run(mysql,input=statement,text=True,capture_output=True,env={**os.environ,'MYSQL_PWD':os.environ['DB_PASS']})
        if r.returncode:raise RuntimeError('Provisioning query failed: '+r.stderr.partition(':')[0])
        return r.stdout.strip()
    peer=sql("SELECT SUBSTRING_INDEX(USER(),'@',-1)")
    if not re.fullmatch(r'[a-zA-Z0-9.:-]+',peer):raise RuntimeError('unexpected MySQL peer')
    registered=sql("SELECT COUNT(*) FROM schema_migrations WHERE file_name='152_oa_business_extensions.sql' AND status='applied'")
    if registered!='1':raise RuntimeError('Migration 152 must be applied first')
    if sys.argv[1:]==['--hr-lifecycle']:
        hr_grants(sql,database,peer)
        return
    if sys.argv[1:]==['--finance-coding']:
        if sql("SELECT COUNT(*) FROM schema_migrations WHERE file_name='163_oa_finance_coding_orders.sql' AND status='applied'")!='1':
            raise RuntimeError('OA finance coding migration required')
        for table in ('oa_office_document_coding','oa_office_document_orders'):
            sql(f"GRANT SELECT, INSERT, DELETE ON `{database}`.`{table}` TO 'oa_formal_extension'@'{peer}'")
        return
    if sys.argv[1:]==['--office-p1']:
        office_p1(sql,database,peer)
        print('OA P1 office privileges and encryption key ready.')
        return
    if sys.argv[1:]==['--office-grants']:
        office_grants(sql,database,peer)
        print('OA office privileges applied.')
        return
    if sys.argv[1:]==['--workflow-grants']:
        workflow_grants(sql,database,peer)
        print('OA workflow privileges applied.')
        return
    if sys.argv[1:]:
        raise RuntimeError('Unsupported invocation')
    directory.mkdir(mode=0o700,exist_ok=True)
    params={}
    for name,user in [('OA_SOURCE_DSN','oa_formal_reader'),('OA_EXTENSION_DSN','oa_formal_extension')]:
        file=directory/(user+'.password')
        existing=sql(f"SELECT COUNT(*) FROM mysql.user WHERE user='{user}' AND host='{peer}'")
        if not file.exists():
            if existing!='0':raise RuntimeError('Refusing to adopt an existing database account')
            file.write_text(secrets.token_hex(32))
        password=file.read_text().strip()
        if existing=='0':sql(f"CREATE USER '{user}'@'{peer}' IDENTIFIED BY '{password}'")
        if user=='oa_formal_reader':
            for tab,cols in reader.items():sql(f"GRANT SELECT ({cols}) ON `{database}`.`{tab}` TO '{user}'@'{peer}'")
        else:
            for tab in tables:sql(f"GRANT SELECT, INSERT, UPDATE, DELETE ON `{database}`.`{tab}` TO '{user}'@'{peer}'")
        params[name]=f'{user}:{password}@tcp({dbhost}:{port})/{database}?parseTime=true&loc=Asia%2FShanghai&charset=utf8mb4'
    workflow_grants(sql,database,peer)
    office_grants(sql,database,peer)
    office_p1(sql,database,peer)
    key=sys.stdin.buffer.read().rstrip(b'\r\n').decode()
    if not key or '\r' in key or '\n' in key:raise RuntimeError('Missing order reader credential')
    params.update(OPS_READER_PASSWORD=key,OA_FORMAL_DATABASE=database,OA_FILES_DIR='/var/lib/yongbo-oa-live/files',TZ='Asia/Shanghai')
    def quote(v):return '"'+v.replace('\\','\\\\').replace('"','\\"')+'"'
    tmp=directory/'service.env.next'
    tmp.write_text(''.join(k+'='+quote(v)+'\n' for k,v in params.items()))
    tmp.chmod(0o600);tmp.replace(directory/'service.env')
    print('Scoped formal OA runtime configured.')
if __name__=='__main__':main()

#!/usr/bin/env python3
"""Independent Docker lifecycle and consistent offline volume backups."""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import sys
import tarfile
import tempfile

ROOT=Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('args',nargs=argparse.REMAINDER)
options=parser.parse_args();args=options.args or ['up','--build','-d']
if args[0]=='restore':
    if len(args)!=4 or args[2]!='--target':parser.error('restore ARCHIVE.tar.gz --target EMPTY_DIRECTORY')
    target=Path(args[3]).resolve()
    if target.exists() and any(target.iterdir()):parser.error('Restore target must be empty')
    target.mkdir(parents=True,exist_ok=True,mode=0o700)
    hashes={}
    with tarfile.open(args[1],'r:gz') as archive:
        for member in archive:
            name=Path(member.name)
            if name.is_absolute() or '..' in name.parts or not member.isfile():parser.error('Unsafe archive')
            output=target/name;output.parent.mkdir(parents=True,exist_ok=True)
            digest=hashlib.sha256()
            with archive.extractfile(member) as original,output.open('xb') as staged:
                for block in iter(lambda:original.read(1024*1024),b''):digest.update(block);staged.write(block)
            output.chmod(0o600);hashes[member.name]=digest.hexdigest()
    manifest=json.loads((target/'backup-manifest.json').read_text())
    if manifest.get('version')!=1 or any(hashes.get(name)!=digest for name,digest in manifest['files'].items()):parser.error('Backup integrity verification failed')
    print('Restored into a separate directory. All checksums verified; live volumes were not overwritten.')
    sys.exit(0)

env=os.environ.copy()
source=Path(env.get('AI_PROVIDER_FILE', str(ROOT.parent/'AIprovider.md')))
if source.exists():
    values=dict(line.split('=',1) for line in source.read_text().splitlines() if '=' in line)
    for name,value in [('AI_BASE_URL',values.get('baseurl','')),('AI_API_KEY',values.get('api','')),('AI_MODEL',values.get('model id','').lower().replace(' ','-'))]:
        env.setdefault(name,value.strip())
private=ROOT/'.data';private.mkdir(exist_ok=True,mode=0o700)
secret_file=private/'installation-secrets.json'
if secret_file.exists():
    installation=json.loads(secret_file.read_text())
else:
    installation={'SECRETS_KEY':secrets.token_hex(16),'SIGNING_SECRET':secrets.token_hex(32)}
    with os.fdopen(os.open(secret_file,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),'w') as output:json.dump(installation,output)
for key,value in installation.items():env.setdefault(key,value)
if not shutil.which('docker'):parser.error('Install Docker Desktop or Docker Engine with Compose first')
ready=subprocess.run(['docker','info'],capture_output=True,timeout=15)
if ready.returncode:
    if sys.platform=='darwin' and shutil.which('colima'):
        config=subprocess.run(['colima','ssh-config'],capture_output=True,text=True,check=True).stdout
        ssh_config=private/'docker-ssh-config';ssh_config.write_text(config);ssh_config.chmod(0o600)
        import shlex
        binary=private/'bin';binary.mkdir(exist_ok=True)
        wrapper=binary/'ssh';wrapper.write_text('#!/bin/sh\nexec /usr/bin/ssh -F '+shlex.quote(str(ssh_config))+' "$@"\n');wrapper.chmod(0o700)
        env['PATH']=str(binary)+os.pathsep+env.get('PATH','')
        env['DOCKER_HOST']='ssh://'+next(line.split()[1] for line in config.splitlines() if line.startswith('Host '))
    else:parser.error('Start Docker Desktop or Docker Engine, then retry')
plugin=subprocess.run(['docker','compose','version'],env=env,capture_output=True)
compose=['docker','compose'] if plugin.returncode==0 else [shutil.which('docker-compose') or 'docker-compose']
compose+=['--project-directory',str(ROOT),'-f',str(ROOT/'compose.yaml')]
def run(command,**kwargs):return subprocess.run(command,env=env,check=True,**kwargs)
def compose_output(*command):return run(compose+list(command),capture_output=True,text=True).stdout.strip()
if args[0]=='config' and not any(arg in ('--quiet','-q') for arg in args):parser.error('Use config --quiet to keep credentials private')
if args[0]=='backup':
    if len(args)!=2:parser.error('backup ARCHIVE.tar.gz')
    target=Path(args[1]).resolve()
    if target.exists():parser.error('Backup target already exists')
    container=compose_output('ps','--all','--quiet','api')
    if not container:parser.error('Create the installation before backing it up')
    running=compose_output('ps','--services','--status','running').splitlines()
    target.parent.mkdir(parents=True,exist_ok=True)
    manifest={'version':1,'product':ROOT.name,'files':{}}
    try:
        if running:run(compose+['stop'])
        descriptor=os.open(target,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
        with os.fdopen(descriptor,'wb') as output,tarfile.open(fileobj=output,mode='w|gz') as archive:
            process=subprocess.Popen(['docker','run','--rm','--volumes-from',container+':ro','alpine:3.23','tar','--exclude=data/models','--exclude=data/job-temp','-cf','-','-C','/','data','work'],env=env,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL)
            with tarfile.open(fileobj=process.stdout,mode='r|') as source_archive:
                for member in source_archive:
                    name=Path(member.name)
                    if not member.isfile():continue
                    if name.is_absolute() or '..' in name.parts:raise RuntimeError('Unsafe volume member')
                    with source_archive.extractfile(member) as original,tempfile.SpooledTemporaryFile(max_size=1024*1024) as staged:
                        digest=hashlib.sha256()
                        for block in iter(lambda:original.read(1024*1024),b''):digest.update(block);staged.write(block)
                        staged.seek(0);member.mode=0o600;archive.addfile(member,staged);manifest['files'][member.name]=digest.hexdigest()
            if process.wait()!=0:raise RuntimeError('Volume backup failed')
            for name,data in [('installation-secrets.json',secret_file.read_bytes())]:
                info=tarfile.TarInfo(name);info.size=len(data);info.mode=0o600;archive.addfile(info,io.BytesIO(data));manifest['files'][name]=hashlib.sha256(data).hexdigest()
            payload=json.dumps(manifest,indent=2).encode();info=tarfile.TarInfo('backup-manifest.json');info.size=len(payload);info.mode=0o600;archive.addfile(info,io.BytesIO(payload))
        print('Consistent backup created. Model caches excluded; installation secrets included.')
    except BaseException:
        target.unlink(missing_ok=True)
        raise
    finally:
        if running:run(compose+['start']+running)

else:
    sys.exit(subprocess.call(compose+args,env=env))

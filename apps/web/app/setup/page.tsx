'use client';
import ActionForm from '../_product/ActionForm';
export default function Page(){return <section><h1>Set up a deployment</h1><p>Enroll a node, connect a repository, create an environment and build an image. Only a ready candidate can take traffic.</p>
<ActionForm title="Enroll node" description="Use the returned enrollment token with the node agent. Capacity comes from its heartbeat." path="/nodes/enroll" fields={[{name:'name',label:'Node name'}]}/>
<ActionForm title="Create project" path="/projects" fields={[{name:'name',label:'Project name'},{name:'repo_url',label:'Repository folder on this installation',initial:'/work/repositories/example'}]}/>
<ActionForm title="Create environment" path={v=>'/projects/'+v.project+'/envs'} fields={[{name:'project',label:'Project',source:'/projects'},{name:'name',label:'Environment name',initial:'staging'}]} transform={v=>({name:v.name})}/>
<ActionForm title="Build image" path="/builds" fields={[{name:'project_id',label:'Project',source:'/projects'},{name:'commit',label:'Commit reference'},{name:'repo_dir',label:'Repository folder'}]}/>
<ActionForm title="Deploy ready image" path="/deployments" fields={[{name:'env_id',label:'Environment ID'},{name:'digest',label:'Built image digest'}]}/>
<ActionForm title="Register domain" path="/domains" fields={[{name:'name',label:'Domain name',initial:'app.localhost'}]}/>
<ActionForm title="Verify domain ownership" description="Confirm a domain you control. DNS verification checks its published TXT token; manual approval is recorded." path={v=>'/domains/'+v.domain+'/verify'} fields={[{name:'domain',label:'Domain',source:'/domains'},{name:'method',label:'Verification method',options:['dns','manual']}]} transform={v=>({method:v.method})}/>
<ActionForm title="Create route" path="/routes" fields={[{name:'domain_id',label:'Domain',source:'/domains'},{name:'env_id',label:'Environment ID'}]}/>
<ActionForm title="Export active routes" path="/routes/export" method="GET" fields={[]}/>
</section>;}

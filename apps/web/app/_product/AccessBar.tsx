'use client';
import { useEffect, useState } from 'react';
import { ACCESS_KEY, accessKey, request } from './client';
export default function AccessBar() {
 const [key,setKey] = useState('');
 const [saved,setSaved] = useState(false);
 const [busy,setBusy] = useState(false);
 const [message,setMessage] = useState('');
 useEffect(() => { const existing=accessKey(); setKey(existing);setSaved(Boolean(existing)); }, []);
 function save(value: string) {
  sessionStorage.setItem(ACCESS_KEY,value.trim());
  setSaved(Boolean(value.trim())); window.location.reload();
 }
 async function bootstrap() {
  setBusy(true);setMessage('');
  try { const result=await request('/keys',{name:'Owner',role:'owner'}); if (!result.api_key) throw new Error('No access key returned'); save(result.api_key); }
  catch(error){setMessage(error instanceof Error ? error.message : 'Could not create access. If already configured, use an existing key.');}
  finally{setBusy(false);}
 }
 return <section className="product-access" aria-label="Workspace access">
  <details open={!saved}>
   <summary>{saved ? 'Workspace access saved for this tab' : 'Connect to your workspace'}</summary>
   <p>On first use, create owner access. For an existing installation, enter your access key.</p>
   <form onSubmit={e=>{e.preventDefault();save(key);}}>
    <label>Access key<input type="password" value={key} autoComplete="off" onChange={e=>setKey(e.target.value)} placeholder="Enter access key" /></label>
    <button type="submit" disabled={!key.trim() || busy}>Connect</button>
    {!saved && <button type="button" disabled={busy} onClick={bootstrap}>{busy ? 'Creating…' : 'Create owner access'}</button>}
    {saved && <button type="button" onClick={()=>{sessionStorage.removeItem(ACCESS_KEY);window.location.reload();}}>Disconnect</button>}
   </form>
   {message && <p role="alert">{message}</p>}
   {saved && <button type="button" onClick={async()=>{try{await navigator.clipboard.writeText(key);setMessage('Access key copied. Store it securely to reconnect later.');}catch{setMessage('Clipboard unavailable. Select and copy the access key field.');}}}>Copy access key for recovery</button>}
   <small>Access is saved for this browser tab. AI provider credentials stay on the server.</small>
  </details>
 </section>;
}

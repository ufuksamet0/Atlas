"use client";
export default function Error({ reset }: { reset: () => void }) {return <section role="alert"><h1>This view could not load</h1><p>Check the workspace connection and try again.</p><button onClick={reset}>Try again</button></section>;}

import{Q as E,R as g}from"./index-4_ODQ3mh.js";function O(u,h,e={}){const o=new AbortController;let t=!1;const i=localStorage.getItem(E);return fetch(`${g}${u}`,{headers:i?{Authorization:`Bearer ${i}`}:{},signal:o.signal}).then(async n=>{var l;if(!n.ok||!n.body)throw new Error(`HTTP ${n.status}`);(l=e.onOpen)==null||l.call(e);const a=n.body.getReader(),s=new TextDecoder;let r="";for(;!t;){const{value:w,done:b}=await a.read();if(b)break;r+=s.decode(w,{stream:!0});let c=r.indexOf(`

`);for(;c>=0;){const m=r.slice(0,c);r=r.slice(c+2);for(const d of m.split(`
`)){if(!d.startsWith("data:"))continue;const f=d.slice(5).trim();if(f)try{h(JSON.parse(f))}catch{}}c=r.indexOf(`

`)}}}).catch(n=>{var a;t||(a=e.onError)==null||a.call(e,n)}).finally(()=>{var n;t||(t=!0,(n=e.onEnd)==null||n.call(e))}),{close(){t=!0,o.abort()}}}export{O as o};

const B='http://127.0.0.1:8090/api/v1';
const login=async(e,p)=>(await (await fetch(B+'/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({email:e,password:p})})).json()).data;
const get=async(p,t)=>(await (await fetch(B+p,{headers:{Authorization:'Bearer '+t}})).json()).data;
const l=await login('siswa@learntrace.test','Siswa123!');
const list=await get('/student/assignments',l.token);
for(const it of list.items){
  const d=await get('/student/assignments/'+it.id,l.token);
  console.log(`id=${it.id} list=${it.status} detail=${d.submission_status} assign=${it.assignment_status}/${d.status} sub=${d.submission_id||'-'}`);
}
console.log('me keys=',Object.keys(await get('/auth/me',l.token)));
const tmp=await login('uigate1794872709173@learntrace.test','Audit123!').catch(()=>null);

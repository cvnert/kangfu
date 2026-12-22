export function setupBoard(token) {
 const el=id=>document.getElementById(id);
 let connected=false, chain=Promise.resolve(), currentPage=0, totalPages=1, lastReply='';
 const labels={ready:'等待提问',listening:'正在聆听',thinking:'正在思考',speaking:'正在播放',error:'请查看电脑'};
 function notice(message){el('device-error').textContent=message;el('device-error').hidden=!message;}
 function update(data){currentPage=data.page??0;totalPages=data.pages??1;el('page-label').textContent=`${currentPage+1} / ${totalPages}`;el('display-state').textContent=labels[data.state]||'已就绪';el('previous').disabled=!connected||currentPage===0;el('next').disabled=!connected||currentPage+1>=totalPages;}
 async function request(path,data){
  const response=await fetch(path,{method:data?'POST':'GET',headers:data?{'Content-Type':'application/json','X-Device-Token':token}:{},body:data?JSON.stringify(data):undefined,signal:AbortSignal.timeout(12000)});
  const body=await response.json();if(!response.ok){if(response.status===503||body.error?.code==='not_connected'){connected=false;el('connection-state').textContent='需要重新连接';el('connection-state').classList.remove('connected');el('previous').disabled=true;el('next').disabled=true;}throw new Error(body.error?.message||'板子连接失败');}return body.data;
 }
 function queue(task){const next=chain.then(task);chain=next.catch(error=>{notice(error.message||'板子连接中断');});return next;}
 async function command(type,fields={}){const data=await request('/v1/commands',{type,...fields});update(data);return data;}
 async function ports(){const items=await request('/v1/ports');el('port').replaceChildren(...items.map(p=>new Option(`${p.name} · ${p.label}`,p.name)));if(!items.length)el('port').add(new Option('请连接开发板 USB',''));el('connect').disabled=!items.length;}
 async function display(text){lastReply=text;el('sync-reply').disabled=!text;if(!connected){el('feedback').textContent='回复已保留，连接板子后点“重新同步最近回复”。';return;}
  return queue(async()=>{notice('');const data=await command('display',{text});el('feedback').textContent=`患者回复已显示 · ${data.text_bytes} 字节校验通过`;});
 }
 const showError=error=>notice(error.message||'设备操作失败');
 function state(value){if(connected)queue(()=>command('status',{state:value})).catch(showError);}
 el('connect').onclick=()=>queue(async()=>{el('connect').disabled=true;notice('');try{const data=await request('/v1/connections',{port:el('port').value});connected=true;update(data);el('connection-state').textContent=el('port').value+' 已连接';el('connection-state').classList.add('connected');el('feedback').textContent='屏幕已就绪，下一条患者回复将自动同步。';}catch(error){connected=false;el('connection-state').textContent='连接失败';throw error;}finally{el('connect').disabled=false;}}).catch(showError);
 el('refresh').onclick=()=>queue(ports).catch(showError);
 el('previous').onclick=()=>queue(()=>command('page',{page:currentPage-1})).catch(showError);
 el('next').onclick=()=>queue(()=>command('page',{page:currentPage+1})).catch(showError);
 el('sync-reply').onclick=()=>display(lastReply).catch(showError);
 queue(ports).catch(showError);
 return {display,state,remember:value=>{lastReply=value;el('sync-reply').disabled=!value;},clear:()=>{const needsClear=connected||!!lastReply;lastReply='';el('sync-reply').disabled=true;return needsClear?queue(()=>command('clear')).catch(showError):Promise.resolve();}};
}

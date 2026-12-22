import {setupSpeechInput} from './speech-input.js';
import {setupBoard} from './board.js';
import {setupPlayer} from './player.js';
import {el,notice,renderSelection,renderConversation} from './training-view.js';

const token=document.querySelector('meta[name="device-token"]').content;
const board=setupBoard(token),player=setupPlayer(board);
let key=sessionStorage.getItem('device.training')||'',state=null,busy=false,voiceBusy=false;
let requestID='',requestText='';

async function post(operation,data={}){
 const response=await fetch('/v1/training/'+operation,{method:'POST',headers:{'Content-Type':'application/json','X-Device-Token':token,'X-Training-Session':key},body:JSON.stringify(data),signal:AbortSignal.timeout(115000)});
 const result=await response.json();
 if(!response.ok){const error=new Error(result.error?.message||'操作失败，请重试');error.status=response.status;error.code=result.error?.code;throw error;}
 return result.data;
}
function controls(){
 const i=state?.inquiry,active=i?.status==='active',blocked=busy||voiceBusy;
 el('login-submit').disabled=busy;el('logout').disabled=blocked;
 el('case').disabled=blocked||active;el('assignment').disabled=blocked||active;
 el('start-inquiry').disabled=blocked||!state||!el('case').value||active;
 el('start-inquiry').textContent=active?'问诊进行中':i?'开始新的问诊':'开始问诊';
 el('message').disabled=!active||busy;el('message').readOnly=voiceBusy||!!i?.pending;
 el('listen').disabled=!active||busy||!!i?.pending;
 el('send-question').disabled=!active||blocked;
 el('send-question').textContent=busy?'正在处理…':i?.pending?'重试上一问题':'发送问题';
 el('finish-inquiry').disabled=!active||blocked||!i.messages.length||!!i.pending;
 for(const button of el('guidance-questions').children)button.disabled=!active||blocked||!!i?.pending;
 document.querySelector('.conversation').dataset.busy=String(busy);
}
function remember(){
 if(state?.inquiry)sessionStorage.setItem('device.resume',JSON.stringify({username:state.user.username,session_id:state.inquiry.session_id,assignment_id:state.inquiry.assignment_id,pending:state.inquiry.pending}));
}
function render(next,selection=false){
 state=next;renderSelection(state,selection);renderConversation(state,question=>{el('message').value=question;el('message').focus();});
 const last=[...(state?.inquiry?.messages||[])].reverse().find(m=>m.role==='patient');
 player.reply(last?.text||'',false);
 board.remember(last?.text||'');
 if(state?.inquiry?.pending){requestID=state.inquiry.pending.id;requestText=state.inquiry.pending.text;el('message').value=requestText;}
 remember();controls();
}
async function clearLogin(){player.clear();const cleared=board.clear();key='';state=null;sessionStorage.removeItem('device.training');render(null);el('message').value='';await cleared;}
async function errorMessage(error){
 if(error.status===401||error.code==='account_disabled'){await clearLogin();notice('登录已失效。请重新登录同一学生账号，恢复已保存的问诊。',true);return;}
 notice(error.name==='TimeoutError'?'等待平台超时。保留当前问题，点击重试即可，不会重复保存。':error.message||'连接失败，请重试',true);
}
async function action(task){
 if(busy||voiceBusy)return;busy=true;controls();
 try{await task();}catch(error){await errorMessage(error);}finally{busy=false;controls();}
}
const speech=setupSpeechInput({token,sendLabel:'发送问题',onText:()=>{},onState:value=>{voiceBusy=value==='listening';if(voiceBusy)player.stop();board.state(value);controls();}});
// Loading and tail decoding also block send/submit, not only the listening stage.
const listen=el('listen').onclick;
el('listen').onclick=async()=>{player.stop();voiceBusy=true;controls();await listen();};
el('stop').onclick=()=>{speech.stop();player.stop();};
el('case').onchange=()=>{renderSelection(state);controls();};
el('assignment').onchange=controls;
el('login-form').onsubmit=event=>{event.preventDefault();action(async()=>{
 notice('正在验证学生账号并读取病例…');
 const credentials={username:el('username').value.trim(),password:el('password').value};
 const data=await post('login',credentials);el('password').value='';key=data.id;sessionStorage.setItem('device.training',key);render(data,true);
 const saved=JSON.parse(sessionStorage.getItem('device.resume')||'null');
 if(saved?.username===data.user.username){render(await post('resume',{session_id:saved.session_id,assignment_id:saved.assignment_id,pending:saved.pending||null}),true);notice('已恢复本次问诊，可以继续提问或查看评分。');}
 else{sessionStorage.removeItem('device.resume');notice(data.cases.length?'登录成功，请选择病例并开始问诊。':'当前没有已发布病例，请联系教师。');}
});};
el('logout').onclick=()=>action(async()=>{await post('logout');sessionStorage.removeItem('device.resume');await clearLogin();notice('已退出账号。');});
el('start-inquiry').onclick=()=>action(async()=>{
 player.clear();requestID='';requestText='';el('message').value='';
 render(await post('start',{case_id:el('case').value,assignment_id:el('assignment').value||null}),true);
 notice('问诊已开始。请向患者问好并了解主要困难。');el('message').focus();
});
el('send-question').onclick=()=>action(async()=>{
 const text=el('message').value.trim();if(!text)throw new Error('请先输入或通过语音识别一条问题。');
 if(!requestID||requestText!==text){requestID=crypto.randomUUID();requestText=text;}
 state.inquiry.pending={id:requestID,text};remember();
 player.stop();board.state('thinking');notice('模拟患者正在回答，请稍候…');
 try{
  const next=await post('message',{message:text,request_id:requestID});render(next);
  el('message').value='';requestID='';requestText='';
  const reply=next.inquiry.messages.at(-1).text;
  await board.display(reply).catch(error=>{notice('患者已回答并保存，屏幕同步失败：'+error.message,true);});
  player.reply(reply);notice('患者已回答，文字已保存。可以继续追问。');
 }catch(error){
  board.state('ready');
  if(error.status!==401){try{render(await post('state'));}catch(restoreError){await errorMessage(restoreError);}}
  throw error;
 }
});
el('message').onkeydown=event=>{if(event.ctrlKey&&event.key==='Enter'&&!el('send-question').disabled)el('send-question').click();};
el('finish-inquiry').onclick=()=>action(async()=>{
 player.stop();board.state('thinking');notice('正在根据完整问诊记录评分，成功后会保存到平台…');
 try{render(await post('submit'));notice('问诊已提交，评分和完整记录已同步到平台。');el('result').scrollIntoView({block:'nearest'});}
 finally{board.state('ready');}
});
async function restore(){
 if(!key){controls();return;}busy=true;controls();
 try{render(await post('state'),true);notice(state.inquiry?'已恢复本次问诊，未重复发送问题。':'已登录，请选择病例。');}
 catch(error){await errorMessage(error);}finally{busy=false;controls();}
}
restore();

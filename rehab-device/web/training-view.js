export const el=id=>document.getElementById(id);
const node=(tag,text,className)=>{const n=document.createElement(tag);if(text!==undefined)n.textContent=text;if(className)n.className=className;return n;};
export function notice(text,failed=false){el('training-status').textContent=text;el('training-status').classList.toggle('failed',failed);el('training-status').setAttribute('role',failed?'alert':'status');}
export function renderSelection(state,refresh=false){
 el('login-form').hidden=!!state;el('selection').hidden=!state;el('logout').hidden=!state;
 el('account-name').textContent=state?.user?.display_name||state?.user?.username||'';
 if(!state)return;
 const chosen=state.inquiry?.case_id||el('case').value;
 if(refresh){el('case').replaceChildren(...state.cases.map(c=>new Option(c.title,c.id)));if(!state.cases.length)el('case').add(new Option('暂无已发布病例，请联系教师',''));if(state.cases.some(c=>c.id===chosen))el('case').value=chosen;}
 const assigned=state.inquiry?.assignment_id||el('assignment').value;
 el('assignment').replaceChildren(new Option('自主实训（不关联作业）',''),...state.assignments.filter(a=>a.case_id===el('case').value&&a.status==='ongoing').map(a=>new Option(a.title,a.id)));
 if([...el('assignment').options].some(o=>o.value===assigned))el('assignment').value=assigned;
 const c=state.cases.find(c=>c.id===el('case').value);const p=c?.patient||{};
 el('case-summary').textContent=c?[p.name,p.sex,p.age?`${p.age} 岁`:null,c.content?.chief_complaint].filter(Boolean).join(' · '):'病例发布后可在这里开始问诊。';
}
export function renderConversation(state,onQuestion){
 const i=state?.inquiry;const messages=i?.messages||[];
 el('transcript').replaceChildren(...messages.map(message=>{
  const row=node('div',undefined,`message-row ${message.role==='user'?'user':'patient'}`);
  row.append(node('span',message.role==='user'?'学':'患','role'),node('div',message.text,'bubble'));return row;
 }));
 el('transcript').scrollTop=el('transcript').scrollHeight;
 el('conversation-empty').hidden=messages.length>0;
 el('conversation-title').textContent=i?.case_title||'康复问诊';
 el('inquiry-meta').textContent=i?`${i.status==='ended'?'已结束':'问诊进行中'} · ${i.message_count??messages.length} 条对话${(i.message_count||0)>100?' · 当前显示最近 100 条':''}`:'从患者的主诉和生活困难开始';
 const guidance=i?.guidance||{};
 el('guidance-feedback').textContent=guidance.feedback||'完成一轮对话后，这里会显示带教建议。';
 el('guidance-questions').replaceChildren(...(guidance.next_questions||[]).map(q=>{const button=node('button',q);button.type='button';button.onclick=()=>onQuestion(q);return button;}));
 el('guidance-missing').replaceChildren(...(guidance.missing_case_data||[]).map(t=>node('li','病例待补充：'+t)));
 renderResult(i?.result);
}
function renderResult(result){
 const target=el('result');target.replaceChildren();target.hidden=!result;if(!result)return;
 target.append(node('h2','本次问诊已提交'),node('div',`${result.score??result.ai_score} / 100`,'result-score'),node('p','评分及完整问诊记录已保存到平台，教师端可查看。'));
 for(const d of result.dimensions||[]){const row=node('div',undefined,'result-dimension');const evidence=d.evidence||d.reason||d.comment||'';row.append(node('strong',`${d.name}  ${d.score} / ${d.max??d.max_score??'—'}`),node('p',Array.isArray(evidence)?evidence.join('；'):evidence));target.append(row);}
 const list=node('ul');for(const s of result.suggestions||[])list.append(node('li',typeof s==='string'?s:s.text||s.suggestion||''));target.append(list,node('p','提交记录：'+result.id,'record-note'));
}

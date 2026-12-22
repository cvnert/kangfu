const el = (id) => document.getElementById(id);
const token = document.querySelector('meta[name="device-token"]').content;
let connected = false, busy = false, page = 0, pages = 1;
const stateLabels = {ready:'等待提问', listening:'正在聆听', thinking:'正在思考', speaking:'正在播放', error:'请查看电脑'};

function controls() {
  for (const id of ['connect','refresh','send','clear','previous','next']) el(id).disabled = busy;
  for (const id of ['send','clear','previous','next']) el(id).disabled ||= !connected;
  el('previous').disabled ||= page === 0;
  el('next').disabled ||= page + 1 >= pages;
  el('connect').disabled ||= !el('port').value;
}
function error(message) { el('error').textContent = message; el('error').hidden = !message; }
function update(data) {
  page = data.page ?? 0; pages = data.pages ?? 1;
  el('page-label').textContent = `${page + 1} / ${pages}`;
  el('display-state').textContent = stateLabels[data.state] || '已就绪';
  controls();
}
async function request(path, data) {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 12000);
  try {
    const response = await fetch(path, {signal:controller.signal, ...(data ? {
      method:'POST', headers:{'Content-Type':'application/json','X-Device-Token':token}, body:JSON.stringify(data)
    } : {})});
    const body = await response.json();
    if (!response.ok) {
      if (response.status === 503 || body.error?.code === 'not_connected') {
        connected = false;
        el('connection-state').textContent = '需要重新连接';
        el('connection-state').classList.remove('connected');
        controls();
      }
      throw new Error(body.error?.message || '操作失败，请重试');
    }
    return body.data;
  } catch (e) {
    if (e.name === 'AbortError') throw new Error('请求超时，请检查 USB 连接后重连');
    throw e;
  } finally { clearTimeout(timeout); }
}
async function action(task) {
  if (busy) return;
  busy = true; error(''); controls();
  try { await task(); } catch (e) { error(e.message); }
  finally { busy = false; controls(); }
}
async function command(type, fields = {}) {
  const data = await request('/v1/commands', {type, ...fields});
  update(data); return data;
}
async function ports() {
  const options = await request('/v1/ports');
  el('port').replaceChildren(...options.map(p => new Option(`${p.name} · ${p.label}`, p.name)));
  if (!options.length) el('port').add(new Option('未找到 ESP32，请连接 USB', ''));
}
el('refresh').onclick = () => action(ports);
el('port').onchange = controls;
el('connect').onclick = () => action(async () => {
  connected = false; el('connection-state').textContent = '正在连接…';
  el('connection-state').classList.remove('connected');
  try {
    const result = await request('/v1/connections', {port:el('port').value});
    connected = true; update(result);
    el('connection-state').textContent = `${el('port').value} 已连接`;
    el('connection-state').classList.add('connected');
    el('feedback').textContent = '已收到板子回执，屏幕初始化正常。';
  } catch (e) { el('connection-state').textContent = '连接失败'; throw e; }
});
el('send').onclick = () => action(async () => {
  const text = el('message').value;
  if (!text.trim()) throw new Error('请先输入文字');
  el('feedback').textContent = '正在发送，等待板子渲染回执…';
  try {
    const result = await command('display', {text});
    el('text-check').textContent = `${result.text_bytes} 字节 · 校验通过`;
    el('feedback').textContent = '板子已完成文字渲染。请查看实体屏幕。';
  } catch (e) { el('feedback').textContent = '本次发送未确认成功。'; throw e; }
});
el('clear').onclick = () => action(async () => {
  await command('clear'); el('text-check').textContent = '已清空'; el('feedback').textContent = '板子屏幕已清空。';
});
el('previous').onclick = () => action(() => command('page', {page:page-1}));
el('next').onclick = () => action(() => command('page', {page:page+1}));
function count() { el('counter').textContent = `${new TextEncoder().encode(el('message').value).length} / 6000 字节`; }
el('message').oninput = count;
el('message').onkeydown = (e) => { if (e.ctrlKey && e.key === 'Enter' && connected && !busy) el('send').click(); };

function boardState(state) {
  if (connected && !busy) action(() => command('status', {state}));
}
el('speak').onclick = () => {
  error('');
  if (!('speechSynthesis' in window)) return error('当前浏览器不支持朗读，请使用 Edge 或 Chrome');
  if (!el('message').value.trim()) return error('请先输入需要朗读的文字');
  window.speechSynthesis.cancel();
  const utterance = new SpeechSynthesisUtterance(el('message').value);
  utterance.lang = 'zh-CN';
  utterance.onstart = () => boardState('speaking');
  utterance.onend = () => boardState('ready');
  utterance.onerror = (e) => {
    boardState('ready');
    if (!['canceled','interrupted'].includes(e.error)) error('电脑朗读失败，请检查浏览器语音和音频输出');
  };
  window.speechSynthesis.speak(utterance);
};
const speechInput = setupSpeechInput({token, onText:count, onState:boardState});
el('stop').onclick = () => { speechInput.stop(); window.speechSynthesis?.cancel(); boardState('ready'); };
count(); controls(); action(ports);
setInterval(async () => {
  if (!connected || busy || document.hidden) return;
  busy = true;
  try { update(await request('/v1/commands', {type:'ping'})); }
  catch (e) { error(e.message); }
  finally { busy = false; controls(); }
}, 4000);
import {setupSpeechInput} from './speech-input.js';

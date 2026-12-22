// The local service owns capture; the browser never needs a cloud Web Speech service.
export function setupSpeechInput({token, onText, onState, sendLabel='发送到屏幕'}) {
  const el = id => document.getElementById(id);
  let session = null, pending = false, timer = null, stopRequested = false, started = 0;
  let captureReady = false, stoppedWhenHidden = false;
  function message(text, failed = false) {
    el('speech-status').textContent = text;
    el('speech-status').classList.toggle('speech-error', failed);
    el('speech-status').setAttribute('role', failed ? 'alert' : 'status');
  }
  function active(value) {
    el('listen').textContent = value ? '结束识别' : '语音输入';
    el('listen').setAttribute('aria-pressed', String(value));
    el('listen').classList.toggle('recording', value);
    el('speak').disabled = value;
    el('message').readOnly = value;
    el('speech-meter').hidden = !value;
  }
  async function post(operation, data = {}, keepalive = false) {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 8000);
    try {
      const response = await fetch(`/v1/speech/${operation}`, {method:'POST',
        headers:{'Content-Type':'application/json','X-Device-Token':token},
        body:JSON.stringify(data), signal:controller.signal, keepalive});
      const body = await response.json();
      if (!response.ok) throw new Error(body.error?.message || '本机语音服务未响应');
      return body.data;
    } finally { clearTimeout(timeout); }
  }
  function release() {
    clearTimeout(timer); timer = null; session = null;
    active(false); onState('ready');
  }
  function failed(error) {
    const id = session?.id;
    release();
    message(error.name === 'AbortError' ? '语音服务连接超时，请重试。录音会在失联后 10 秒内自动停止。'
      : error.message || '语音服务连接中断，录音会在失联后 10 秒内自动停止。', true);
    if (id) post('stop', {id}, true).catch(() => {
      message('本机语音服务连接中断。录音会在失联后 10 秒内自动停止，请刷新页面重试。', true);
    });
  }
  function render(data) {
    if (data.device || data.state === 'listening') captureReady = true;
    if (data.device) el('speech-source').textContent = `${data.engine || 'SenseVoice'} · ${data.device}`;
    if (data.warning) {
      el('speech-warning').textContent = data.warning;
      el('speech-warning').hidden = false;
    }
    if (data.text) { el('message').value = data.text; onText(); }
    el('audio-level').value = data.level || 0;
    if (data.state === 'error') {
      release(); message(data.error || '本机语音识别失败，请重试。', true); return;
    }
    if (!data.active) {
      release();
      if (data.text) message(`识别完成。请校对上方文字，再点击“${sendLabel}”。`);
      else if (stoppedWhenHidden) message('页面切换后已自动停止语音输入，原有文字已保留。回到此页后可重新开始。');
      else if (!captureReady) message('语音输入在麦克风打开前已取消，原有文字已保留。请重新点击，等待“正在聆听”后再说话。');
      else message('麦克风已连接，但本次没有识别到语音，原有文字已保留。请对着显示的麦克风说话，并观察音量条是否变化。', true);
      return;
    }
    if (data.state === 'loading' || data.state === 'starting') message('正在准备中文识别模型，请稍候…');
    else if (data.state === 'processing') {
      el('speech-meter').hidden = true;
      message('录音已停止，正在识别最后一句…');
    }
    else if (data.state === 'stopping' || stopRequested) message('正在停止，整理识别结果…');
    else {
      if (!started) { started = Date.now(); onState('listening'); }
      const seconds = Math.floor((Date.now() - started) / 1000);
      message(`正在聆听 · ${seconds} 秒 / 最长 60 秒。说完点击“结束识别”。`);
    }
  }
  function schedule() {
    clearTimeout(timer);
    if (session) timer = setTimeout(poll, 400);
  }
  async function poll() {
    const id = session?.id;
    if (!id) return;
    try {
      const data = await post('poll', {id});
      if (session?.id !== id) return;
      render(data); schedule();
    } catch (error) { if (session?.id === id) failed(error); }
  }
  async function stop() {
    stopRequested = true;
    if (!session) return;
    const id = session.id;
    message('正在停止，整理识别结果…');
    try {
      const data = await post('stop', {id});
      if (session?.id === id) { render(data); schedule(); }
    } catch (error) { failed(error); }
  }
  el('listen').onclick = async () => {
    if (pending) { stopRequested = true; return; }
    if (session) return stop();
    pending = true; stopRequested = false; started = 0;
    captureReady = false; stoppedWhenHidden = false;
    el('speech-warning').hidden = true; el('speech-warning').textContent = '';
    window.speechSynthesis?.cancel();
    active(true); message('正在启动本机中文识别…');
    try {
      const data = await post('start');
      session = data; render(data);
      if (document.hidden) stoppedWhenHidden = true;
      if (stopRequested || document.hidden) await stop();
      schedule();
    } catch (error) { failed(error); }
    finally { pending = false; }
  };
  document.addEventListener('visibilitychange', () => {
    if (document.hidden && (session || pending)) {
      stoppedWhenHidden = true;
      stop();
    }
  });
  window.addEventListener('pagehide', () => {
    stopRequested = true;
    if (session) post('stop', {id:session.id}, true).catch(() => {
      // The server's heartbeat lease also closes capture when this page disappears.
      message('页面连接已结束，录音将在 10 秒内自动停止。', true);
    });
  });
  return {stop};
}

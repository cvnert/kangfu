export function setupPlayer(board) {
 const el=id=>document.getElementById(id);let text='',generation=0,watchdog;
 function stop(){generation++;clearTimeout(watchdog);window.speechSynthesis?.cancel();board.state('ready');el('playback-status').textContent='';}
 function play(){
  stop();if(!text)return;
  if(!window.speechSynthesis){el('playback-status').textContent='当前浏览器不支持朗读；回复文字和屏幕显示仍可使用。';return;}
  const id=generation;const sentence=new SpeechSynthesisUtterance(text);sentence.lang='zh-CN';sentence.rate=1;
  const voices=window.speechSynthesis.getVoices();sentence.voice=voices.find(v=>v.lang.toLowerCase()==='zh-cn')||null;
  sentence.onstart=()=>{if(id===generation){clearTimeout(watchdog);board.state('speaking');el('playback-status').textContent='正在朗读患者回复…';}};
  sentence.onend=()=>{if(id===generation){clearTimeout(watchdog);board.state('ready');el('playback-status').textContent='朗读结束，可以继续提问。';}};
  sentence.onerror=event=>{if(id===generation&&!['canceled','interrupted'].includes(event.error)){clearTimeout(watchdog);board.state('ready');el('playback-status').textContent='朗读未成功，请点击“重播患者回复”或检查电脑声音输出。';}};
  watchdog=setTimeout(()=>{if(id===generation)el('playback-status').textContent='浏览器尚未开始朗读，请点击“重播患者回复”。';},5000);
  window.speechSynthesis.speak(sentence);
 }
 el('speak').onclick=play;
 el('auto-speak').onchange=()=>{sessionStorage.setItem('device.autoSpeak',String(el('auto-speak').checked));if(!el('auto-speak').checked)stop();};
 el('auto-speak').checked=sessionStorage.getItem('device.autoSpeak')!=='false';
 window.addEventListener('pagehide',stop);
 return {stop,play,reply(value,autoplay=true){text=value;el('speak').disabled=!text;if(autoplay&&el('auto-speak').checked)play();},clear(){stop();text='';el('speak').disabled=true;}};
}

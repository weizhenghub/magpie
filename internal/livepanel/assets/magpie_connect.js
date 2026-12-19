// RelayMeter rendering with lifecycle owned by the host, including hidden windows.
(async()=>{
 'use strict';await window.magpiePrefsReady;
 const T=(key,vars)=>{let s=window.__lpT?window.__lpT(key):key;if(vars)for(const k of Object.keys(vars))s=s.split('{'+k+'}').join(String(vars[k]));return s};
 // Keep only a bounded number of states, preferring active requests when the
 // cap is hit. Large finished payloads are stripped so the WebView2 renderer
 // does not retain long assistant/thinking strings after cards are gone.
 const states=new Map(),rendered=new Map(),present=new Set();let lastPrefs='',busy=false;
 window.__magpieConnection='connecting';
 const connection=document.createElement('div');connection.className='lp-observer-connection';connection.setAttribute('role','status');document.querySelector('#panel-drag-region').append(connection);
 function showConnection(){connection.textContent=window.__magpieConnection==='reconnecting'?T('侧栏连接正在重连；不代表上游请求失败'):''}
 const es=new EventSource('events');es.onopen=()=>{window.__magpieConnection='connected';showConnection()};es.onerror=()=>{window.__magpieConnection='reconnecting';showConnection()};
 function trimStates(){
  while(states.size>192){
   let victim=states.keys().next().value;
   for(const [id,s] of states){if(s&&s.phase==='done'){victim=id;break}}
   states.delete(victim);rendered.delete(victim);
  }
 }
 es.onmessage=e=>{try{
  const s=JSON.parse(e.data);if(!s||!s.request_id)return;
  if(s.phase==='done'){s.assistant_text='';s.thinking_text='';}
  states.set(s.request_id,s);trimStates();
 }catch(error){console.error(error)}};
 let mode='idle';
 function applyPrefs(p,appearance){
  const look=window.MagpieLiveUI.appearance(p,appearance,matchMedia('(prefers-color-scheme: dark)').matches);
  window.setTheme(look.theme);document.documentElement.dataset.skin=look.skin;
  const key=JSON.stringify(p);if(key===lastPrefs)return;lastPrefs=key;window.magpieLivePrefs=p;
  document.documentElement.style.setProperty('--lp-ep-fraction',p.epListVh/100);
  window.setConcurrent(p.concurrent);window.setAutoExtend(p.extend);window.setMinCols(p.minCols);window.setMaxCols(p.maxCols);window.setToolsClearSec(p.toolsSec);window.setToolsCap(p.toolsCap);window.setEpListVh(p.epListVh);window.setToolsAlways(p.toolsAlways);window.setPanelFrameless(p.frameless);window.setListFont(p.font);
 }
 // Cheap change key: updated_ms changes on every bus publish; never serialize
 // the full (up to 64 KiB) text just to compare one request.
 function sig(s){return `${s.updated_ms||0}|${s.phase||''}|${s.status||0}|${s.error||''}|${s.tool_use_json?s.tool_use_json.length:0}`}
 function findCard(id){for(const el of document.querySelectorAll('[data-rid]'))if(el.dataset.rid===id)return el;return null}
 let timer=0;
 async function poll(){
  if(busy)return;busy=true;let delay=400;
  try{
   const v=await window.magpieReadPanel();applyPrefs(v.prefs,v.appearance);showConnection();
   window.ghostSetBallVisible(v.prefs.floatBall);window.ghostSetBallSize(56);
   // Match the reference's serial collapse: shrink first, then hide the surface
   // and flip the cap; otherwise the cap stretches across the shrinking window.
   if(v.expanded){window.ghostSetExpanded(true);mode=v.ghost;window.ghostSetState(mode)}
   else if(!v.prefs.floatBall||outerWidth<=60&&outerHeight<=60){window.ghostSetExpanded(false);mode=v.ghost;window.ghostSetState(mode)}
   window.ghostSetStreaming(v.streaming);
   const active=new Set(Object.keys(v.requests));
   for(const id of [...present])if(!active.has(id)){window.relayLiveClear(id);present.delete(id);rendered.delete(id)}
   for(const id of [...states.keys()])if(!active.has(id))states.delete(id);
   for(const id of [...rendered.keys()])if(!active.has(id))rendered.delete(id);
   // A collapsed floating ball hides the panel with display:none. Updating
   // hundreds of hidden cards / endpoint rows on every SSE delta was the main
   // WebView2 memory and CPU sink, so drop the DOM while collapsed and rebuild
   // from the latest states on the next expansion.
   if(!v.expanded||document.visibilityState==='hidden'){
    if(!v.expanded){for(const id of [...present])window.relayLiveClear(id);present.clear();rendered.clear()}
    window.__magpiePanelView=v;delay=v.expanded?200:400;return;
   }
   delay=100;
   for(const [id,timeout]of Object.entries(v.requests)){
    const s=states.get(id);if(!s)continue;const key=sig(s);
    if(rendered.get(id)!==key){
     const ev={...s,phase:s.phase==='waiting'?'calling':s.phase,api_key:T('（凭据已隐藏）')};
     if(ev.tool_use_json)try{ev.tool_use_json=JSON.stringify(JSON.parse(ev.tool_use_json).map((t,i)=>({...t,id:id+':'+(t.id||i)})))}catch{}
     window.relayLiveEvent(ev);rendered.set(id,key);present.add(id);
     const el=findCard(id);
     if(el){el.title=window.MagpieLiveUI&&window.MagpieLiveUI.errorText?window.MagpieLiveUI.errorText(s.error||''):(s.error||'');el.querySelectorAll('.live-panel-token-value').forEach((val,i)=>{if(!(['input_tokens','output_tokens','cache_read_input_tokens','cache_creation_input_tokens'][i]in(s.usage_live||{})))val.textContent='—'})}
    }
    if(timeout)window.relayLiveTimeout(id,T('连接中断（无结束符）'));
    const card=findCard(id);
    if(card){
     const info=window.MagpieLiveUI.describe(s,Date.now(),timeout);
     const badge=card.querySelector('.lp-rid-badge');if(badge){badge.textContent=info.label;badge.dataset.stage=info.kind;badge.title=info.detail}
     let details=card.querySelector('.lp-observation');
     if(!details){details=document.createElement('div');details.className='lp-observation';for(const name of ['route','metrics','error']){const line=document.createElement('div');line.className='lp-observation-'+name;details.append(line)}card.querySelector('.live-panel-rid-head').after(details)}
     details.hidden=!v.prefs.details;
     details.querySelector('.lp-observation-route').textContent=info.route+' · '+info.wire;
     details.querySelector('.lp-observation-metrics').textContent=info.metrics;
     details.querySelector('.lp-observation-error').textContent=info.detail;
    }
   }
   window.__magpiePanelView=v;
  }catch(error){console.error(error)}finally{busy=false;timer=setTimeout(poll,delay)}
 }
 await poll();window.addEventListener('pagehide',()=>{clearTimeout(timer);es.close()});
})();
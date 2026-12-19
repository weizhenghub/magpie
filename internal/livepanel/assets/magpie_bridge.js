// Bridge for RelayMeter's original ghost_panel.html/live_panel.js.
(() => {
 "use strict";
 const T=key=>{try{return window.__lpT?window.__lpT(key):key}catch(_){return key}};
 // Intrinsic content height must never depend on the HWND being animated.
 // Match RelayMeter's capH packing basis; viewport vh creates a resize loop.
 let layoutBasis=0;
 function updateLayoutBasis(){const next=Math.max(360,Math.min((screen.availHeight||900)-80,900));if(next!==layoutBasis){layoutBasis=next;document.documentElement.style.setProperty('--lp-layout-height',next+'px')}}
 updateLayoutBasis();window.addEventListener('resize',updateLayoutBasis);
 function applyLanguage(v){
  const lang=v&&v.appearance&&v.appearance.lang;if(!lang)return;
  if(typeof window.__lpSetLang==='function')window.__lpSetLang(lang);else window.__lpPendingLang=lang;
 }
 const read=async()=>{
  const r=await fetch('/lab/panel',{cache:'no-store'});
  if(!r.ok)throw Error(T('侧栏状态读取失败'));
  const v=await r.json();applyLanguage(v);return v;
 };
 window.magpieReadPanel=read;
 window.magpiePrefsReady=read().then(v=>(window.magpieLivePrefs=v.prefs));
 window.magpieWindow=async(action,extra={})=>{const r=await fetch('/lab/window',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action,...extra})});if(!r.ok)throw Error(await r.text())};
 const pref=async fn=>{await window.magpiePrefsReady;return fn(window.magpieLivePrefs)};
 window.pywebview={api:{
  panel_close:()=>window.magpieWindow('hide'), ballClicked:()=>window.magpieWindow('ball'),
  get_live_panel_api_key:async()=>({api_key:T('（凭据已隐藏）')}),
  get_live_panel_concurrent:()=>pref(p=>({enabled:p.concurrent})),
  get_live_panel_layout_hint:()=>pref(p=>({auto_extend:p.extend,max_cols:p.maxCols,panel_width:400})),
  get_live_panel_min_cols:()=>pref(p=>({value:p.minCols,min_cols:p.minCols})),
  get_live_panel_tools_always:()=>pref(p=>({enabled:p.toolsAlways})),
  get_live_panel_list_font:()=>pref(p=>({value:p.font})),
  get_main_geometry:async()=>(await fetch('/lab/geometry')).json(),
  live_panel_layout:cols=>window.magpieWindow('layout',{cols}),
  live_panel_content_height:height=>window.magpieWindow('height',{height:Math.round(height)})
 }};
 let gesture=null,pending=null,flushing=null;
 function flush(){if(flushing)return flushing;flushing=(async()=>{while(pending){const next=pending;pending=null;await window.magpieWindow('geometry',next)}})().finally(()=>{flushing=null});return flushing}
 document.addEventListener('pointerdown',e=>{
  if(e.button!==0||e.target.closest('button,input,select,details'))return;
  const cap=e.target.closest('#ghost-cap'),bar=e.target.closest('#panel-drag-region');if(!cap&&!bar)return;
  if(cap){const r=cap.getBoundingClientRect(),dx=(e.clientX-r.left)/r.width*100-50,dy=(e.clientY-r.top)/r.height*100-50;if(dx*dx+dy*dy>24*24)return;}
  if(!window.magpieLivePrefs?.floatBall)return; // dock mode remains attached to the main window
  gesture={x:e.screenX,y:e.screenY,left:screenX,top:screenY,source:cap?'cap':'panel',moved:false};
  window.magpieWindow('dragstart',{source:gesture.source}).catch(console.error);e.target.setPointerCapture(e.pointerId);e.preventDefault();
 });
 document.addEventListener('pointermove',e=>{if(!gesture)return;const dx=e.screenX-gesture.x,dy=e.screenY-gesture.y;if(Math.abs(dx)+Math.abs(dy)>3)gesture.moved=true;if(gesture.moved){pending={x:gesture.left+dx,y:gesture.top+dy};flush().catch(console.error)}});
 async function end(cancelled){if(!gesture)return;const g=gesture;gesture=null;await flush();await window.magpieWindow('dragend');if(!cancelled&&!g.moved&&g.source==='cap')await window.magpieWindow('ball')}
 document.addEventListener('pointerup',()=>end(false).catch(console.error));document.addEventListener('pointercancel',()=>end(true).catch(console.error));
})();
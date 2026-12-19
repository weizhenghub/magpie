// Pure presentation rules shared by the native sidebar and UI tests.
(function(root){
  'use strict';
  // In the sidebar, live_panel.js has already installed window.__lpT. Node's
  // unit tests run without a page, where the Chinese source text is returned.
  function T(key,vars){
    let text=key;
    if(typeof window!=='undefined'&&typeof window.__lpT==='function')text=window.__lpT(key);
    if(vars)for(const name of Object.keys(vars))text=text.split('{'+name+'}').join(String(vars[name]));
    return text;
  }
  function errorText(error){
    if(!error)return '';
    const http=/^网关返回 HTTP (\d+)$/.exec(error);
    if(http)return T('网关返回 HTTP {status}',{status:http[1]});
    return /^(客户端取消或连接已关闭|连接结束，未观察到协议结束标记|客户端写入失败)$/.test(error)?T(error):error;
  }
  function describe(s,now=Date.now(),timedOut=false){
    const done=s.phase==='done',error=s.error||'';
    let label=T('等待路由'),kind='waiting';
    if(done){label=error?T('请求失败'):T('已完成');kind=error?'error':'done';if(/取消|客户端.*关闭|客户端写入失败/.test(error))label=T('已取消')}
    else if(timedOut){label=T('静默超时');kind='error'}
    else if(s.activity==='tool'){label=T('生成工具调用');kind='tool'}
    else if((s.phase==='calling'||s.phase==='waiting')&&s.tries>1){label=T('重试 · 等待上游');kind='waiting'}
    else if(s.activity==='thinking'&&!s.thinking_done){label=T('思考中');kind='thinking'}
    else if(s.activity==='waiting_text'||s.thinking_done&&!s.assistant_text){label=T('等待正文');kind='waiting'}
    else if(s.activity==='text'||s.assistant_text){label=T('正文输出');kind='streaming'}
    else if(s.last_byte_ms){label=T('已收到上游数据');kind='streaming'}
    else if(s.tries>1){label=T('重试 · 等待上游');kind='waiting'}
    else if(s.upstream){label=T('等待上游首字节');kind='waiting'}
    const end=done?s.updated_ms||now:now;
    const age=Math.max(0,end-(s.started_at||end/1000)*1000);
    const seconds=ms=>T('{sec}秒',{sec:(Math.max(0,ms)/1000).toFixed(1)});
    const bytes=(s.bytes_received||0)<1024?(s.bytes_received||0)+' B':((s.bytes_received||0)/1024).toFixed(1)+' KiB';
    const metrics=[T('总计 {sec}',{sec:seconds(age)}),T('首字节 {sec}',{sec:s.last_byte_ms?seconds(s.first_byte_ms||0):'—'}),T('接收 {bytes}',{bytes})];
    if(!done&&s.last_byte_ms)metrics.push(T('静默 {sec}',{sec:seconds(now-s.last_byte_ms)}));
    if(s.tries)metrics.push(T('上游尝试 {n} 次',{n:s.tries}));
    if(s.status)metrics.push(`HTTP ${s.status}`);
    const parts=[];
    if(timedOut&&!done)parts.push(T('超过配置的静默阈值，侧栏将按原逻辑收起；请求本身未被侧栏取消。'));
    else if(error)parts.push(errorText(error));
    if(done&&s.status>=400&&!s.upstream)parts.push(T('请求在选择上游前结束，请检查模型名称、供应商开关或路由。'));
    if(s.truncated)parts.push(T('侧栏已达到显示上限，客户端响应不受影响。'));
    return {label,kind,detail:parts.join(T('；')),metrics:metrics.join(' · '),route:s.upstream||T('尚未选定上游'),wire:`${s.inbound_wire||'?'} → ${s.outbound_wire||'?'}`};
  }
  function appearance(p,host,dark){
    const requested=p.theme==='follow'?(host?.theme||'system'):p.theme;
    return {theme:requested==='system'?(dark?'dark':'light'):requested,skin:p.skin||'relaymeter'};
  }
  const api={describe,appearance,errorText};
  if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.MagpieLiveUI=api;
})(typeof window==='undefined'?globalThis:window);
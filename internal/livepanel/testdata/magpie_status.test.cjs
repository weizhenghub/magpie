const {test}=require('node:test'),assert=require('node:assert/strict');
const {describe,appearance}=require('../assets/magpie_status.js');
test('phase labels distinguish routing, first byte, thinking, text, tools and retries',()=>{
  for(const [s,label] of [
    [{},'等待路由'],[{upstream:'up',tries:1},'等待上游首字节'],[{upstream:'up',tries:2},'重试 · 等待上游'],
    [{activity:'thinking'},'思考中'],[{activity:'waiting_text'},'等待正文'],[{activity:'text'},'正文输出'],
    [{activity:'thinking',thinking_done:true},'等待正文'],[{phase:'calling',tries:2,assistant_text:'old partial'},'重试 · 等待上游'],
    [{activity:'tool'},'生成工具调用'],[{last_byte_ms:1500},'已收到上游数据'],[{phase:'done'},'已完成'],
    [{phase:'done',error:'客户端取消或连接已关闭'},'已取消'],[{phase:'done',error:'HTTP 404'},'请求失败'],
  ])assert.equal(describe(s).label,label);
});
test('failure before routing explains missing upstream, without claiming provider failure',()=>{
  const s=describe({phase:'done',status:404,error:'网关返回 HTTP 404'});
  assert.match(s.detail,/选择上游前/);assert.equal(s.route,'尚未选定上游');
  assert.doesNotMatch(describe({phase:'done',status:500,error:'错误',upstream:'up'}).detail,/选择上游前/);
});
test('done freezes elapsed, first byte zero is valid, watchdog does not claim cancellation',()=>{
  const s={phase:'done',started_at:1,updated_ms:2500,last_byte_ms:1000,first_byte_ms:0};
  assert.equal(describe(s,3000).metrics,describe(s,9000).metrics);assert.match(describe(s).metrics,/首字节 0.0秒/);
  assert.match(describe({},3000,true).detail,/未被侧栏取消/);
});
test('follow uses main theme or system; explicit sidebar theme remains independent',()=>{
  assert.equal(appearance({theme:'follow'},{theme:'dark'},false).theme,'dark');
  assert.equal(appearance({theme:'follow'},{theme:'system'},true).theme,'dark');
  assert.equal(appearance({theme:'follow'},{theme:'system'},false).theme,'light');
  assert.equal(appearance({theme:'day',skin:'minimal'},{theme:'dark'},true).theme,'day');
});

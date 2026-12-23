'use strict'
const $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)]
const shapes={
link:'M9 8H6a4 4 0 0 0 0 8h3M15 8h3a4 4 0 0 1 0 8h-3M7 12h10',
home:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
matrix:'M3 4h18v16H3zM9 4v16m6-16v16M3 10h18M3 15h18',
server:'M4 3h16q1 0 1 1v5q0 1-1 1H4q-1 0-1-1V4q0-1 1-1ZM4 14h16q1 0 1 1v5q0 1-1 1H4q-1 0-1-1v-5q0-1 1-1ZM7 6.5h1M7 17.5h1',
refresh:'M20 11a8 8 0 1 0-2 6M20 4v7h-7',lock:'M10 4H4v16h6m-1-8h12m-5-5 5 5-5 5',plus:'M12 4v16M4 12h16',close:'M6 6l12 12M6 18 18 6',next:'M9 5l7 7-7 7',
search:'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0zm-2 5 6 6',
ok:'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M7.5 12l3 3 6-6',
warn:'M10.4 4a1.85 1.85 0 0 1 3.2 0l8 14a1.8 1.8 0 0 1-1.6 2.7H4a1.8 1.8 0 0 1-1.6-2.7zM12 9v4m0 3v.3',
down:'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M8 12h8',
windows:'M3 5l8-1v7H3zM14 3.5 21 2v9h-7zM3 14h8v6l-8-1zM14 14h7v8l-7-1.4z',
linux:'M3 4h18v16H3zM7 9l3 3-3 3m6 0h4'}
const icon=k=>`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${shapes[k]}"/></svg>`
$$('[data-i]').forEach(el=>el.insertAdjacentHTML('afterbegin',icon(el.dataset.i)))
const esc=s=>String(s).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
const offline=location.protocol==='file:'
const demo=offline||new URLSearchParams(location.search).get('demo')==='1'
let realOnly=!demo&&localStorage.getItem('pulse-real-only')==='yes'
let links=[],realNodes=[],reportURL='',publicReportURL=''
const labels={stale:'来源失联',ok:'正常',warn:'告警',down:'离线',pending:'待接入'}, keys=['CPU','Memory','Disk'],names=['CPU','内存','磁盘最高'],colors=['var(--cpu)','var(--memory)','var(--disk)']
let span=3600, now, nodes=[], service='', seq=0, token=sessionStorage.getItem('pulse')||''
const ago=t=>t<60?t+' 秒前':t<3600?Math.floor(t/60)+' 分钟前':t<86400?Math.floor(t/3600)+' 小时前':Math.floor(t/86400)+' 天前'
const time=t=>new Date(t*1000).toTimeString().slice(0,5)
const average=a=>a.length?a.reduce((s,x)=>s+x,0)/a.length:null
const value=x=>x==null?'—':(x<90&&x>=89.5?'<90':Math.round(x))+'%'
function example(Now=Math.floor(Date.now()/1000),range=span){
 const rows=[
 ['db-prod-01','华东 · 上海','数据库',34,73,94,9],['web-us-02','美西 · 硅谷','Web 服务',23,45,39,750],['worker-sg-01','亚太 · 新加坡','任务调度',96,68,42,15],
 ['api-prod-01','华东 · 上海','API 服务',32,48,36,6],['web-hk-01','中国香港','Web 服务',26,61,48,18],['cache-prod-01','华北 · 北京','缓存服务',17,74,35,8],
 ['api-sg-02','亚太 · 新加坡','API 服务',51,55,32,3],['db-hk-02','中国香港','数据库',15,64,53,7],['web-prod-02','华东 · 上海','Web 服务',37,51,43,21],
 ['web-cn-01','华北 · 北京','Web 服务',28,59,39,6],['api-us-01','美西 · 硅谷','API 服务',46,61,44,13],['worker-cn-03','华北 · 北京','任务调度',34,53,36,8]]
 return {Now,Nodes:rows.map(([Name,Region,Service,CPU,Memory,Disk,age],j)=>{
 const State=age>90?'down':Math.max(CPU,Memory,Disk)>=90?'warn':'ok'
 const Trend=Array.from({length:60},(_,i)=>{
 if(age>90&&(59-i)*range/60<age)return null
 if(i===59)return [CPU,Memory,Disk]
 let x=i+Math.log(range)*4, wave=Math.sin(x*.32)+Math.sin(x*.93)*.45+Math.cos(x*1.6)*.28
 return [Math.max(3,Math.min(95,Math.min(CPU,55)+wave*8+Math.cos(j+x)*6+((i+4)%19<3?18:0))),Math.min(85,Memory)+Math.sin(x*.23)*4+wave*2+Math.sin(j+x),Disk+Math.sin(x*.26)*1.6]
 })
 const win=j%3===1
 const drives=win?[['D:',1024,Disk],['C:',128,Disk-12],['F:',512,Disk-20],['G:',256,Disk-6]]:[['/data',1024,Disk],['/',128,Disk-12],['/backup',512,Disk-20]]
 const Volumes=drives.sort((a,b)=>b[2]-a[2]).map(([Path,gib,pct])=>({Path,Total:gib*2**30,Available:Math.round(gib*2**30*(100-pct)/100)}))
 return {ID:'example-'+j,Example:true,Name,Region,Service,State,Trend,Last:{At:Now-age,CPU,Memory,Disk,Volumes,OS:win?'windows':'linux',Uptime:546103+j*115964},Hours:Array.from({length:24},(_,i)=>i===23?State:(i===11&&j===0||i===17&&j===4)?'warn':'ok')}
 })}
}
async function api(path,method='GET',body,base='/api/nodes'){
 const res=await fetch(base+path,{method,headers:{Authorization:'Bearer '+token,'Content-Type':'application/json'},body:body&&JSON.stringify(body),signal:AbortSignal.timeout(12000)})
 if(res.status===401){
  sessionStorage.removeItem('pulse');token=''
  pluginRequest++;installed=[];updateWidgets()
  pluginMenu.hidden=true;closePlugins();$('#shortcuts').replaceChildren()
  throw Error('管理密钥无效，请重新输入。')
 }
 if(!res.ok&&base==='/api/federation')throw Error(({400:'请检查接收地址、登记文件和设备清单。每个目标最多选择 64 台本地设备。',404:'登记已移除，请刷新页面。',409:'该名称或 Hub 已登记，请检查已有连接。'})[res.status]||'保存失败，请检查 Hub 和数据目录。')
 if(!res.ok)throw Error(({400:method==='PATCH'?'请检查名称、所属服务和区域，去掉换行或制表符。':'请检查名称和 HTTPS 地址。',404:'找不到这台服务器，请刷新列表。',409:'服务器名称已存在，请换一个名称。'})[res.status]||'请求失败，请检查 Hub 连接。')
 if(res.status!==204)return res.json()
}
function chart(el,rows,range=span,end=now){
 const series=Array.from({length:60},(_,i)=>keys.map((_,j)=>average(rows.map(n=>n.Trend[i]?.[j]).filter(x=>x!=null))))
 const latest=keys.map(k=>average(rows.filter(n=>n.State==='ok'||n.State==='warn').map(n=>n.Last[k])))
 let lines=''
 for(let i=0;i<=4;i++)lines+=`<path d="M0 ${25*i}H590" stroke="var(--grid)" stroke-dasharray="3 4" vector-effect="non-scaling-stroke"/>`
 colors.forEach((c,k)=>{
 let path=''
 series.forEach((p,i)=>{
 if(p[k]==null)return
 let y=100-p[k],x=i*10
 path+=(series[i-1]?.[k]==null?'M':'L')+x+' '+y+' '
 if(series[i+1]?.[k]==null)lines+=`<path d="M${x} ${y}h0.01" stroke="${c}" stroke-width="6" stroke-linecap="round" vector-effect="non-scaling-stroke"/>`
 })
 lines+=`<path d="${path}" fill="none" stroke="${c}" stroke-width="2.3" stroke-linejoin="round" vector-effect="non-scaling-stroke"/>`
 })
 el.innerHTML=`<div class="legend">${names.map((n,j)=>`<span><i class="dot" style="background:${colors[j]}"></i>${n} <b>${value(latest[j])}</b></span>`).join('')}</div><div class="plot">${[100,75,50,25,0].map(n=>`<label style="top:${100-n}%">${n}%</label>`).join('')}<svg viewBox="0 0 590 100" preserveAspectRatio="none" role="img" aria-label="资源使用率趋势">${lines}</svg><div class="times">${Array.from({length:7},(_,i)=>'<span>'+time(end-range*(6-i)/6)+'</span>').join('')}</div><div class="guide" hidden></div><div class="tooltip" hidden></div></div>`
 const plot=el.querySelector('.plot'),tip=plot.querySelector('.tooltip'),guide=plot.querySelector('.guide')
 if(!series.some(p=>p[0]!=null))plot.insertAdjacentHTML('beforeend','<div class="empty">等待采集端上报</div>')
 plot.onpointermove=e=>{
 const x=Math.max(0,Math.min(1,(e.clientX-plot.getBoundingClientRect().left)/plot.clientWidth)),i=Math.round(x*59)
 guide.hidden=tip.hidden=false;guide.style.left=i/59*100+'%';tip.style.left=(x*plot.clientWidth+(x>.5?-138:10))+'px'
 tip.innerHTML=time(end-(59-i)*range/60)+names.map((n,k)=>'<br>'+n+' '+value(series[i][k])).join('')
 }
 plot.onpointerleave=()=>tip.hidden=guide.hidden=true
}
const historyBar=n=>'<div class="history">'+n.Hours.map((s,i)=>`<i class="${s}" title="${time(now-(24-i)*3600)} 至 ${time(now-(23-i)*3600)} · ${labels[s]||'无数据'}"></i>`).join('')+'</div>'
const badge=s=>`<span class="badge ${s}">${labels[s]}</span>`
const issue=n=>['down','warn'].includes(n.State)
const mark=n=>n.Example?'<span class="sample">示例</span>':''
const severity=['stale','down','warn','pending','ok']
function applySource(){
 const samples=realOnly?[]:example(now).Nodes
 nodes=[...realNodes,...samples].sort((a,b)=>Number(!!a.Example)-Number(!!b.Example)||severity.indexOf(a.State)-severity.indexOf(b.State)||a.Name.localeCompare(b.Name))
 const toggle=$('#switch')
 if(!demo){
  const action=realOnly?'显示全部设备':'只看真实设备'
  toggle.hidden=false
  toggle.className='source-toggle'
  toggle.setAttribute('aria-label',action)
  toggle.setAttribute('aria-pressed',String(realOnly))
  toggle.innerHTML='<i></i><span>'+action+'</span>'
 }
 $('#sources').textContent=demo?'示例数据':realOnly?'仅真实设备':realNodes.length+' 真实 · '+samples.length+' 示例'
 render()
}
const diskName=m=>m.Volumes?.[0]?.Path||'系统盘'
const desc=n=>n.State==='down'?'已中断上报 '+ago(now-n.Last.At).slice(0,-1):keys.map((k,i)=>n.Last[k]>=90?(k==='Disk'?diskName(n.Last):names[i])+' '+value(n.Last[k]):'').filter(Boolean).join(' · ')
const volumeUsage=v=>100*(v.Total-v.Available)/v.Total
function usageBar(pct,index,path=''){
 const label=esc(path)
 return `<div class="meter${pct>=90?' high':''}">${path?`<bdi title="${label}">${label}</bdi>`:''}<span class="track" aria-hidden="true"><i style="width:${pct}%;background:${pct>=90?'#e29927':colors[index]}"></i></span><span>${value(pct)}</span></div>`
}
function resourceCells(n){
 const m=['stale','down'].includes(n.State)?null:n.Last
 const volumes=m?.Volumes||[]
 const systemPath=m?.OS==='windows'?(m.SystemDrive||'C:'):'/'
 const system=volumes.find(v=>v.Path===systemPath)
 const others=volumes.filter(v=>v!==system).sort((a,b)=>a.Path.localeCompare(b.Path,'en',{numeric:true}))
 const empty='<span class="muted">—</span>'
 const systemBar=system?usageBar(volumeUsage(system),2,system.Path):m&&!volumes.length?usageBar(m.Disk,2):empty
 const business=others.map(v=>usageBar(volumeUsage(v),2,v.Path)).join('')
 return `<td class="cpu" data-label="CPU">${m?usageBar(m.CPU,0):empty}</td>
 <td class="memory" data-label="内存">${m?usageBar(m.Memory,1):empty}</td>
 <td class="system" data-label="系统盘">${systemBar}</td>
 <td class="business${m?.OS==='windows'?' drives':''}" data-label="综合业务区">${business||empty}</td>`
}
function table(){
 const q=$('#query').value.toLowerCase().trim(),r=$('#region').value,s=$('#status').value
 const origin=$('#origin').value
 const rows=nodes.filter(n=>(!origin||(origin==='local'?!n.OriginID&&!n.Example:n.OriginID===origin))&&(!service||n.Service===service)&&(!r||n.Region===r)&&(!s||(s==='issue'?issue(n):n.State===s))&&(n.Name+' '+n.Service+' '+(n.Last?.OS||'')).toLowerCase().includes(q))
 $('#count').textContent=rows.length
 $('#scope').hidden=!service
 $('#scope').innerHTML='服务：'+esc(service)+'<button class="sub">清除筛选</button>'
 $('#scope button').onclick=()=>filter('')
 $('#list').innerHTML=rows.map(n=>{
 let m=n.Last
 return `<tr data-id="${n.ID}"><td><button class="node"><span class="symbol">${icon(m?.OS||'server')}</span><span><strong>${mark(n)}${esc(n.Name)}</strong><small>${n.Origin?esc(n.Origin)+' · ':''}${esc(n.Service)} · ${m?m.OS==='linux'?'Linux':'Windows':'待接入'}</small></span></button></td><td>${esc(n.Region)}</td><td>${badge(n.State)}</td>
 ${resourceCells(n)}
 <td>${historyBar(n)}</td><td class="muted">${m?ago(Math.max(0,now-m.At)):'—'}</td><td>${icon('next')}</td></tr>`
 }).join('')
 $('#empty').hidden=!!rows.length
 $('#empty').textContent=nodes.length?'没有匹配的服务器，请调整筛选条件。':'点击「添加服务器」，配置第一台采集端。'
}
function filter(s,r='',svc=''){
 service=svc;$('#origin').value='';$('#query').value='';$('#region').value=r;$('#status').value=s
 location.hash='nodes';table()
}
function render(){
 const tab=location.hash.slice(1),active=['nodes','matrix','links'].includes(tab)?tab:'home'
 $$('nav > a').forEach(a=>a.classList.toggle('active',a.hash==='#'+active))
 $('h1').textContent=$('nav a.active').textContent
 const managing=active==='links'
 $('#links').hidden=!managing
 $('#add').hidden=$('#summary').hidden=managing
 $('#overview').hidden=active!=='home';$('#fleet').hidden=managing||active==='matrix';$('#matrix').hidden=active!=='matrix'
 renderLinks(managing)
 if(managing)return
 $('#summary').innerHTML=['all','ok','warn','down'].map((s,i)=>`<button data-state="${i?s:''}"><span class="symbol ${s}">${icon(i?s:'server')}</span><span><small>${['服务器总数','运行正常','资源告警','已离线'][i]}</small><b>${i?nodes.filter(n=>n.State===s).length:nodes.length}</b></span></button>`).join('')
 const issues=nodes.filter(issue)
 $('#alertCount').textContent=issues.length;$('#allAlerts').hidden=!issues.length
 $('#issues').innerHTML=issues.slice(0,3).map(n=>`<button class="issue" data-id="${n.ID}"><span class="symbol ${n.State}">${icon(n.State)}</span><span><strong>${mark(n)}${esc(n.Name)}</strong><small>${n.Origin?esc(n.Origin)+' · ':''}${esc(desc(n))}</small></span><small>${esc(n.Service)}</small>${icon('next')}</button>`).join('')||'<div class="empty">'+(nodes.some(n=>n.Last)?'当前没有资源告警或离线服务器':'等待首次上报')+'</div>'
 chart($('#chart'),nodes)
 const regions=[...new Set(nodes.map(n=>n.Region))].sort(),services=[...new Set(nodes.map(n=>n.Service))].sort(),selected=$('#region').value
 $('#region').innerHTML='<option value="">全部区域</option>'+regions.map(r=>'<option>'+esc(r)+'</option>').join('')
 if(regions.includes(selected))$('#region').value=selected
 table()
 $('#matrix').innerHTML='<h2>服务与区域 <span>按最严重的节点状态显示</span></h2>'+(nodes.length?`<div class="scroll"><table><thead><tr><th>服务</th>${regions.map(r=>'<th>'+esc(r)+'</th>').join('')}</tr></thead><tbody>${services.map((svc,i)=>'<tr><td>'+esc(svc)+'</td>'+regions.map((r,j)=>{
 const group=nodes.filter(n=>n.Service===svc&&n.Region===r)
 const worst=severity.find(s=>group.some(n=>n.State===s))
 const examples=group.filter(n=>n.Example).length
 return '<td>'+(group.length?`<button data-s="${i}" data-r="${j}">${badge(worst)} ${group.length} 台${examples?'<span class="sample">示例 '+examples+'</span>':''}</button>`:'—')+'</td>'
 }).join('')+'</tr>').join('')}</tbody></table></div>`:'<div class="empty">添加服务器后，即可按服务和区域查看。</div>')
 $$('#matrix button').forEach(b=>b.onclick=()=>filter('',regions[b.dataset.r],services[b.dataset.s]))
}
async function refresh(range=span){
 const request=++seq
 $('#refresh').disabled=true
 try{
 const data=demo?{Now:Math.floor(Date.now()/1000),Nodes:[]}:await api('?span='+range)
 if(request!==seq)return
 span=range;selectPeriod($('#period'),span)
 now=data.Now;links=data.Links||[];realNodes=data.Nodes;reportURL=data.ReportURL||'';publicReportURL=data.PublicReportURL||''
 $('#stamp').textContent='更新于 '+new Date(now*1000).toTimeString().slice(0,8)
 applySource();$('main').hidden=false;$('#login').hidden=true;$('#notice').hidden=true
 if(!demo){
  sessionStorage.setItem('pulse',token)
  refreshPlugins()
 }
 }catch(e){
 if(!token&&!demo||$('main').hidden){$('#login').hidden=false;$('main').hidden=true;$('#auth .error').textContent=e.message}
 else{$('#notice').textContent='刷新失败，当前显示上次数据。'+e.message;$('#notice').hidden=false}
 }finally{if(request===seq)$('#refresh').disabled=false}
}
const dialog=$('dialog')
function show(title,html){
 $('#edit-node').hidden=true
 $('#edit-node').onclick=null
 $('dialog h2').textContent=title;$('#body').innerHTML=html
 dialog.scrollTop=0
 if(!dialog.open)dialog.showModal()
}
const nodeFields=`<label>服务器名称<input name="Name" required maxlength="32" placeholder="例如 db-prod-01"></label>
 <label>所属服务<input name="Service" required maxlength="32" placeholder="例如 数据库"></label>
 <label>区域<input name="Region" required maxlength="32" placeholder="例如 华东"></label>`
function editNode(n){
 show('编辑服务器信息',`<form id="edit-form" autocomplete="off">
 ${nodeFields}
 <p>修改后，服务器列表和状态矩阵会同步更新。</p>
 <p class="error" role="alert"></p>
 <div class="actions"><button type="button" class="box">取消</button><button class="primary" type="submit">保存</button></div></form>`)
 const form=$('#edit-form'),fields=$$('#edit-form input'),error=form.querySelector('.error')
 const save=form.querySelector('.primary'),cancel=form.querySelector('.box')
 for(const field of fields)field.value=n[field.name]
 form.oninput=()=>{error.textContent=''}
 form.elements.Name.select()
 const back=()=>{detail(n);$('#edit-node').focus()}
 cancel.onclick=back
 form.onsubmit=async e=>{
  e.preventDefault()
  if(save.disabled)return
  const changes={}
  for(const field of fields){
   const value=field.value.trim()
   if(!value){error.textContent='请输入'+field.labels[0].textContent+'。';field.focus();return}
   if(value!==n[field.name])changes[field.name]=value
  }
  if(!Object.keys(changes).length){back();return}
  for(const field of fields)field.readOnly=true
  save.disabled=cancel.disabled=true
  save.textContent='保存中…';error.textContent=''
  try{
   await api('/'+n.ID,'PATCH',changes)
   Object.assign(n,changes)
   const current=realNodes.find(node=>node.ID===n.ID)
   if(current)Object.assign(current,changes)
   applySource()
   if(dialog.open&&form.isConnected)back()
   refresh()
  }catch(err){
   for(const field of fields)field.readOnly=false
   save.disabled=cancel.disabled=false
   save.textContent='保存';error.textContent=err.message
   form.elements.Name.select()
  }
 }
}
function capacity(bytes){
 const units=['B','KiB','MiB','GiB','TiB','PiB','EiB']
 let i=0
 while(bytes>=1024&&i<units.length-1){bytes/=1024;i++}
 return Number(bytes.toFixed(bytes<10?2:1))+' '+units[i]
}
function diskDetails(n){
 const m=n.Last,volumes=m.Volumes
 const heading='<h2>磁盘使用情况<span>'+(['down','stale'].includes(n.State)?'最后一次上报':'')+'</span></h2>'
 if(!volumes?.length)return heading+'<p>系统盘 '+value(m.Disk)+'。升级采集端后可查看各盘容量。</p>'
 return heading+'<ul class="volumes">'+volumes.map(v=>{
  const pct=volumeUsage(v),warning=pct>=90
  return `<li class="${warning?'high':''}"><div class="row"><bdi>${esc(v.Path)}</bdi><strong>${warning?'告警 · ':''}${pct<90?Math.min(89.9,Number(pct.toFixed(1))):Number(pct.toFixed(1))}%</strong></div>
  <div class="track"><i style="width:${pct}%;background:${warning?'#e29927':colors[2]}"></i></div>
  <small>可用 ${capacity(v.Available)} · 总计 ${capacity(v.Total)}</small></li>`
 }).join('')+'</ul>'
}
function selectPeriod(group,range){
 for(const button of group.querySelectorAll('button'))button.setAttribute('aria-pressed',String(Number(button.value)===range))
}
function detailTrend(n){
 const group=$('#single-period'),el=$('#single'),error=$('#trend-error')
 let current=span,request=0
 chart(el,[n])
 group.onclick=async e=>{
  const range=Number(e.target.value)
  if(!range)return
  const id=++request
  error.textContent=''
  selectPeriod(group,range)
  el.setAttribute('aria-busy',String(range!==current))
  if(range===current)return
  try{
   const data=n.Example?example(now,range):await api('?span='+range)
   if(id!==request||!el.isConnected)return
   const node=data.Nodes.find(row=>row.ID===n.ID)
   if(!node)throw Error('找不到这台服务器，请刷新列表。')
   chart(el,[node],range,data.Now)
   current=range
  }catch(err){
   if(id!==request||!el.isConnected)return
   selectPeriod(group,current)
   error.textContent='切换失败，仍显示近 '+current/3600+' 小时。'+err.message
  }finally{
   if(id===request)el.setAttribute('aria-busy','false')
  }
 }
}
function detail(n){
 const m=n.Last
 show(n.Name,`<p>${n.Origin?esc(n.Origin)+' · 只读　':''}${mark(n)}${badge(n.State)}　${esc(n.Region)} / ${esc(n.Service)}</p>
 ${m?`<dl><dt>操作系统</dt><dd>${m.OS==='linux'?'Linux':'Windows'}</dd><dt>最后上报</dt><dd>${new Date(m.At*1000).toLocaleString()}</dd><dt>采样时已运行</dt><dd>${Math.floor(m.Uptime/86400)} 天 ${Math.floor(m.Uptime/3600)%24} 小时</dd></dl>${diskDetails(n)}<div class="row trend-heading"><h2>资源趋势</h2><div id="single-period" class="period" role="group" aria-label="单机资源趋势时间范围">${$('#period').innerHTML}</div></div><div id="single"></div><p id="trend-error" class="error" role="alert"></p><p>近 24 小时 · 每格一小时</p>${historyBar(n)}<p>绿色表示采样正常，橙色表示出现告警，红色表示整小时未上报，灰色表示无数据。</p>`:n.Origin?'<p>尚未收到采样，请在来源 Hub 检查设备。</p>':'<p>请使用下载的配置文件启动采集端。</p>'}
 <p>任一资源使用率达到 90% 时告警。连续 90 秒没有上报时标记为离线。</p>${n.Example||n.Origin?'':'<button class="danger" id="delete">撤销凭据并移除</button>'}`)
 if(m)detailTrend(n)
 if(n.Example||n.Origin)return
 $('#edit-node').hidden=false
 $('#edit-node').onclick=()=>editNode(n)
 $('#delete').onclick=()=>{
 show('移除 '+n.Name,'<p>凭据将立即失效，历史数据也将删除。重新接入需要签发新凭据。</p><button id="confirm" class="danger">确认移除</button><p class="error"></p>')
 $('#confirm').onclick=async()=>{try{await api('/'+n.ID,'DELETE');dialog.close();refresh()}catch(e){$('#body .error').textContent=e.message}}
 }
}
function enroll(){
 if(offline){show('离线预览','<p>请先在服务器上启动 Hub，登录后添加真实设备。</p>');return}
 if(demo){show('接入真实服务器','<p>当前为演示模式。登录私有控制台后，可为每台服务器签发独立的采集配置。</p><a href="/" class="primary">进入私有控制台</a>');return}
 show('添加服务器',`<form id="new">
 ${nodeFields}
 <label hidden>采集端上报地址<select id="network"></select></label>
 <label>自定义上报地址<input name="Endpoint" type="url" required placeholder="https://hub.example.com:9443"></label>
 <p>配置包含此节点的私钥，仅本次可以下载。请妥善保管。</p><p class="error" role="alert"></p><button class="primary">生成接入配置</button></form>`)
 const f=$('#new')
 const network=$('#network')
 if(reportURL)network.add(new Option('内网 · '+reportURL,reportURL))
 if(publicReportURL)network.add(new Option('外网 · '+publicReportURL,publicReportURL))
 if(network.length){
  network.parentElement.hidden=false
  network.add(new Option('自定义地址',''))
  network.onchange=()=>{
   f.Endpoint.parentElement.hidden=!!network.value
   f.Endpoint.value=network.value||localStorage.getItem('custom-endpoint')||''
  }
  network.onchange()
 }else f.Endpoint.value=localStorage.getItem('endpoint')||''
 f.onsubmit=async e=>{
 e.preventDefault();let b=f.querySelector('button');b.disabled=true
 const data=Object.fromEntries([...new FormData(f)].map(([k,v])=>[k,v.trim()]))
 try{
 const cfg=await api('','POST',data)
 if(!network.value)localStorage.setItem(network.length?'custom-endpoint':'endpoint',data.Endpoint)
 show('配置已生成','<p>将 agent.json 和采集程序放在目标服务器的同一固定目录。前台运行和安装服务任选一种。</p><button class="primary" id="download">下载 agent.json</button><p>Windows 临时运行请双击 Start-Agent.cmd。安装开机自启服务请右键 Install-Agent.cmd，选择「以管理员身份运行」。</p><p>Linux x64 建议使用 /data/PulseHub-Agent。进入该目录，临时运行用</p><pre>sh start-agent.sh</pre><p>安装开机自启服务用（systemd 247 及以上）</p><pre>sudo sh install-agent.sh</pre>')
 const target=document.createElement('p')
 target.className='config-target'
 target.textContent=data.Name+' → '+data.Endpoint
 $('#body').prepend(target)
 $('#download').onclick=()=>{const a=document.createElement('a');a.href=URL.createObjectURL(new Blob([JSON.stringify(cfg)],{type:'application/json'}));a.download='agent.json';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),3000)}
 refresh()
 }catch(err){f.querySelector('.error').textContent=err.message;b.disabled=false}
 }
}
$('#auth').onsubmit=async e=>{e.preventDefault();token=e.target.token.value.trim();e.target.token.value='';await refresh();$("#lock").hidden=!token}
$('#lock').onclick=()=>{sessionStorage.removeItem('pulse');location.href='/'}
$('#switch').hidden=!demo
$('#switch').textContent=offline?'离线预览':'演示数据 · 退出'
$('#switch').classList.toggle('demo',demo)
$('#switch').onclick=()=>{
 if(offline){enroll();return}
 if(demo){location.href='/';return}
 realOnly=!realOnly
 localStorage.setItem('pulse-real-only',realOnly?'yes':'no')
 service='';$('#region').value='';$('#status').value='';$('#query').value=''
 applySource()
}
$('#lock').hidden=demo||!token
$('#add').onclick=enroll
$('#close').onclick=()=>dialog.close()
dialog.onclose=()=>$('#body').replaceChildren()
$('#allAlerts').onclick=()=>filter('issue')
$('#summary').onclick=e=>{const b=e.target.closest('button');if(b)filter(b.dataset.state)}
$('#period').onclick=e=>{if(e.target.value)refresh(Number(e.target.value))}
$('#query').oninput=$('#region').onchange=$('#status').onchange=table
$('#list').onclick=$('#issues').onclick=e=>{const row=e.target.closest('[data-id]');if(row)detail(nodes.find(n=>n.ID===row.dataset.id))}
$('#refresh').onclick=()=>refresh()
window.onhashchange=()=>{if(now)render()}
const linkAPI=(path,method,body)=>api(path,method,body,'/api/federation')
function renderLinks(managing){
 const incoming=links.filter(l=>l.Direction==='in')
 const outgoing=links.filter(l=>l.Direction==='out')
 const select=$('#origin'),current=select.value
 select.replaceChildren(new Option('全部自治域',''),new Option('本地设备','local'))
 for(const l of incoming)select.add(new Option(l.Name,l.ID))
 if([...select.options].some(o=>o.value===current))select.value=current
 select.hidden=!incoming.length
 const lost=incoming.filter(l=>l.Last&&now-l.Last>=90)
 const notice=$('#link-notice')
 notice.hidden=managing||!lost.length
 notice.textContent=lost.map(l=>l.Name).join('、')+' 来源失联，设备状态暂时未知。'
 if(!managing)return
 const row=l=>{
  const sending=l.Direction==='out'
  const [state,label]=l.Problem?['warn','发送失败']:!l.Last?['pending',sending?'等待发送':'等待接入']:now-l.Last>=90?['stale',sending?'同步中断':'来源失联']:['ok','同步正常']
  return `<div class="peer"><div><strong>${sending?'本机 → ':''}<bdi>${esc(l.Name)}</bdi>${sending?'':' → 本机'}</strong><small>${esc(l.Problem||l.Endpoint||'mTLS · 只读')}</small></div>
   <span class="badge ${state}">${label}</span><span>${l.Count} 台</span><small>${l.Last?ago(Math.max(0,now-l.Last)):'尚未同步'}</small>
   <div class="actions"><button class="sub" data-peer="${l.ID}" data-action="open">${sending?'选择共享设备':'查看来源设备'}</button>
   <button class="sub" data-peer="${l.ID}" data-action="remove">${sending?'断开':'撤销'}</button></div></div>`
 }
 $('#outgoing').innerHTML=outgoing.map(row).join('')||'<div class="peer-empty">暂无出站连接。请先在目标 Hub 点击「授权入站连接」，生成登记文件 federation.json。</div>'
 $('#incoming').innerHTML=incoming.map(row).join('')||'<div class="peer-empty">暂无入站连接。只向外共享设备状态时，无需配置入站连接。</div>'
}
function linkForm(title,html,button,submit){
 if(demo){show('Hub 互联','<p>登录实际运行的 Hub 后，即可签发或导入登记文件。</p>');return}
 show(title,`<form id="link-form">${html}<p role="alert" class="error"></p><button class="primary" type="submit">${button}</button></form>`)
 const f=$('#link-form'),send=f.querySelector('[type=submit]')
 f.onsubmit=async e=>{
  e.preventDefault()
  send.disabled=true
  try{
   const result=await submit(f)
   if(!f.isConnected)return
   if(result){
    show('登记文件已生成','<p>请将文件安全交给来源 Hub 的管理员，在对方的「出站连接 → 添加出站连接」中导入。文件包含专属私钥，仅本次可下载。</p><button id="get-link" class="primary">下载 federation.json</button>')
    $('#get-link').onclick=()=>{
     const a=document.createElement('a')
     a.download='federation.json'
     a.href=URL.createObjectURL(new Blob([JSON.stringify(result,null,2)],{type:'application/json'}))
     a.click()
     setTimeout(()=>URL.revokeObjectURL(a.href),3000)
    }
   }else dialog.close()
   await refresh()
  }catch(err){f.querySelector('.error').textContent=err.message}
  finally{send.disabled=false}
 }
 return f
}
$('#receive-link').onclick=()=>{
 linkForm('授权入站连接',`<label>来源 Hub 名称<input name="Name" required maxlength="32" placeholder="例如 Hub1"></label>
 <label>本机的接收地址<input name="Endpoint" type="url" required list="endpoints" placeholder="https://hub3.example.com:19443" value="${esc(reportURL)}"></label>
 <datalist id="endpoints">${[reportURL,publicReportURL].filter(Boolean).map(url=>`<option value="${esc(url)}"></option>`).join('')}</datalist>
 <p>填写来源 Hub 能访问的本机 HTTPS 地址，支持 IP、域名或 DDNS。每份登记文件只交给一个来源 Hub。</p>`,'生成登记文件',
 f=>linkAPI('/incoming','POST',{Name:f.elements.Name.value.trim(),Endpoint:f.elements.Endpoint.value.trim()}))
}
function shareForm(link){
 const locals=realNodes.filter(n=>!n.OriginID)
 const checks=locals.map(n=>`<label><input type="checkbox" name="device" value="${n.ID}" ${link?.Selected?.includes(n.ID)?'checked':''}><span>${esc(n.Name)}<small>${esc(n.Service)} · ${esc(n.Region)}</small></span></label>`).join('')
 const f=linkForm(link?'选择共享设备':'添加出站连接',`
 <label>目标 Hub 名称<input name="Name" required maxlength="32" placeholder="例如 Hub3" value="${esc(link?.Name||'')}"></label>
 ${link?'':'<label>目标 Hub 签发的 federation.json<input type="file" accept=".json" required name="file"></label>'}
 <div id="link-address" class="config-target"></div>
 <div class="row"><strong>本地设备</strong><small id="chosen"></small></div>
 <div class="choices">${checks||'<p>请先在本机添加真实设备。</p>'}</div>
 <p>本机每 30 秒向目标 Hub 发送所选设备的名称、服务、区域和指标。取消勾选后，目标 Hub 会在下次成功同步时移除该设备和历史。</p>`,link?'保存选择':'开始共享',
 form=>{
  const selected=new FormData(form).getAll('device')
  if(!link&&!credential)throw Error('请先导入有效的登记文件。')
  return linkAPI('/outgoing'+(link?'/'+link.ID:''),link?'PUT':'POST',{Name:form.elements.Name.value.trim(),Credential:credential,Selected:selected})
 })
 if(!f)return
 let credential
 const address=$('#link-address')
 address.textContent=link?.Endpoint||''
 function count(){
  const total=f.querySelectorAll(':checked').length
  $('#chosen').textContent='已选 '+total+' / 64'
  f.querySelector('[type=submit]').disabled=total>64||(!link&&(!total||!credential))
 }
 f.onchange=count
 if(!link)f.elements.file.onchange=async e=>{
  const file=e.target.files[0]
  credential=undefined
  address.textContent=''
  count()
  if(!file)return
  try{
   if(file.size>16384)throw Error()
   const c=JSON.parse(await file.text())
   if(!f.isConnected||file!==e.target.files[0])return
   if(!c.Cert||!c.Key||!c.CA||!c.Endpoint?.startsWith('https://')||!c.Endpoint.endsWith('/federation/report'))throw Error()
   address.textContent='将发送到 '+c.Endpoint
   credential=c
  }catch{address.textContent='请选择目标 Hub 签发的 federation.json。'}
  count()
 }
 count()
}
$('#send-link').onclick=()=>shareForm()
$('#origin').onchange=table
$('#links').onclick=e=>{
 const b=e.target.closest('[data-peer]')
 if(!b)return
 const l=links.find(item=>item.ID===b.dataset.peer)
 if(!l)return
 const sending=l.Direction==='out'
 if(b.dataset.action==='remove'){
  const message=sending?'本机将停止向该目标 Hub 发送数据。若要清除对方保留的数据，请先取消全部勾选并等同步成功，或请目标 Hub 撤销登记。':'该来源 Hub 的登记文件将失效，本机保存的该来源设备和历史也会移除。'
  linkForm((sending?'断开 ':'撤销 ')+l.Name,'<p>'+message+'</p>','确认'+(sending?'断开':'撤销'),()=>linkAPI('/'+l.Direction+'/'+l.ID,'DELETE'))
 }else if(sending)shareForm(l)
 else{filter('');$('#origin').value=l.ID;table()}
}
const pluginMenu=$('#plugins'),widgets=new Map()
let installed=[],pluginRequest=0,pluginError=''
function closePlugins(){pluginMenu.open=false}
document.addEventListener('click',event=>{if(!pluginMenu.contains(event.target))closePlugins()})
pluginMenu.onkeydown=event=>{
 if(event.key==='Escape'){closePlugins();pluginMenu.querySelector('summary').focus()}
}
pluginMenu.onfocusout=event=>{if(event.relatedTarget&&!pluginMenu.contains(event.relatedTarget))closePlugins()}
function updateWidgets(){
 const wanted=new Set(installed.filter(p=>p.Online&&p.Overview).map(p=>p.ID))
 for(const [id,assets] of widgets){
  if(wanted.has(id))continue
  window.dispatchEvent(new Event('pulse-unmount-'+id))
  assets.forEach(el=>el.remove())
  widgets.delete(id)
 }
 for(const id of wanted){
  if(widgets.has(id))continue
  const base='/plugins/'+id+'/',css=document.createElement('link'),js=document.createElement('script')
  css.rel='stylesheet';css.href=base+'widget.css';js.src=base+'widget.js'
  widgets.set(id,[css,js])
  js.onerror=()=>{css.remove();js.remove();if(widgets.get(id)?.includes(js))widgets.delete(id)}
  document.head.append(css,js)
 }
}
async function refreshPlugins(){
 const request=++pluginRequest
 pluginMenu.hidden=false
 try{
  const res=await fetch('/api/plugins',{headers:{Authorization:'Bearer '+token},signal:AbortSignal.timeout(4000)})
  if(!res.ok)throw Error()
  const rows=await res.json()
  if(request!==pluginRequest)return
  installed=rows
  pluginError=''
  $('#shortcuts').innerHTML=rows.filter(p=>p.Online).map(p=>`<a href="/plugins/${p.ID}/">${esc(p.Name)}</a>`).join('')
  updateWidgets()
 }catch{if(request===pluginRequest)pluginError='暂时无法读取插件列表，请稍后重试。'}
 if(request===pluginRequest&&$('#plugin-list'))renderPlugins()
}
function renderPlugins(){
 const list=$('#plugin-list')
 if(!list)return
 list.innerHTML=installed.map(p=>`<div class="plugin-row"><div><strong>${esc(p.Name)}</strong><small>v${esc(p.Version)}</small></div>
 <span class="badge ${p.Online?'ok':p.Enabled?'warn':'pending'}">${p.Online?'运行中':p.Enabled?'不可用':'入口已关'}</span>
 <button class="sub" data-plugin="${p.ID}">${p.Enabled?'关闭入口':'开启入口'}</button></div>`).join('')||'<p>暂无插件。安装插件包并启动容器后，菜单会自动更新。</p>'
 $('#plugin-error').textContent=pluginError
}
$('#manage-plugins').onclick=()=>{
 closePlugins()
 show('插件管理','<p>关闭入口后，菜单和概览会隐藏对应插件，后台任务继续运行。</p><div id="plugin-list"></div><p id="plugin-error" class="error" role="alert"></p><button id="check-plugins" class="box">重新检查</button>')
 renderPlugins()
 $('#check-plugins').onclick=refreshPlugins
 $('#plugin-list').onclick=async e=>{
  const button=e.target.closest('[data-plugin]')
  if(!button)return
  const p=installed.find(item=>item.ID===button.dataset.plugin)
  if(!p)return
  button.disabled=true
  try{
   const res=await fetch('/api/plugins/'+p.ID,{method:'PUT',headers:{Authorization:'Bearer '+token,'Content-Type':'application/json'},body:JSON.stringify({Enabled:!p.Enabled}),signal:AbortSignal.timeout(6000)})
   if(!res.ok)throw Error()
   await refreshPlugins()
  }catch{button.disabled=false;if($('#plugin-error'))$('#plugin-error').textContent='无法更改入口，请检查插件清单和数据目录。'}
 }
 refreshPlugins()
}
if(demo||token)refresh()
else $('#login').hidden=false
setInterval(()=>{if((token||demo)&&!document.hidden&&!dialog.open&&!$('#refresh').disabled)refresh()},15000)

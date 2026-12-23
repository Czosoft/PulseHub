// Run before styles load, including on plugin pages that share Hub styles.
;(()=>{
 const key='pulse-theme',system=matchMedia('(prefers-color-scheme: dark)')
 const meta=document.querySelector('meta[name="theme-color"]')||document.head.appendChild(document.createElement('meta'))
 meta.name='theme-color'
 let menu,mode='auto'
 function apply(){
  const dark=mode==='dark'||(mode==='auto'&&system.matches)
  document.documentElement.dataset.theme=dark?'dark':'light'
  meta.content=dark?'#151d23':'#ffffff'
  if(!menu)return
  for(const button of menu.querySelectorAll('button')){
   button.setAttribute('aria-pressed',String(button.value===mode))
   if(button.value===mode){
    const label='切换主题，当前为'+button.textContent
    menu.querySelector('summary').setAttribute('aria-label',label)
    menu.querySelector('summary').title=label
   }
  }
 }
 function restore(){
  try{
   const saved=localStorage.getItem(key)
   mode=['light','dark'].includes(saved)?saved:'auto'
  }catch{}
  apply()
 }
 restore()
 system.addEventListener('change',()=>{if(mode==='auto')apply()})
 window.addEventListener('storage',event=>{if(event.key===key||event.key===null)restore()})
 window.addEventListener('pageshow',event=>{if(event.persisted)restore()})
 document.addEventListener('DOMContentLoaded',()=>{
  menu=document.querySelector('header #theme')
  if(!menu)return
  apply()
  const close=()=>{menu.open=false;menu.querySelector('summary').focus({preventScroll:true})}
  for(const button of menu.querySelectorAll('button'))button.onclick=()=>{
   mode=button.value
   try{localStorage.setItem(key,mode)}catch{}
   apply()
   close()
  }
  menu.onkeydown=event=>{if(event.key==='Escape'&&menu.open)close()}
  menu.onfocusout=event=>{if(event.relatedTarget&&!menu.contains(event.relatedTarget))menu.open=false}
  document.addEventListener('click',event=>{if(!menu.contains(event.target))menu.open=false})
 })
})()

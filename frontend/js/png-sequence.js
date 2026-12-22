export const fadeFrames=6,fadeDelay=5;
export function sequenceDuration(frames){
 return frames.reduce((sum,f,i)=>sum+f.duration+(f.fade&&i<frames.length-1?fadeFrames*fadeDelay:0),0);
}
export function sequenceAt(frames,time){
 let remaining=Math.max(0,time);
 for(let i=0;i<frames.length;i++){
  const f=frames[i];
  if(remaining<f.duration||i===frames.length-1)return {index:i,alpha:0};
  remaining-=f.duration;
  if(f.fade){
   if(remaining<fadeFrames*fadeDelay)return {index:i,alpha:(Math.floor(remaining/fadeDelay)+1)/(fadeFrames+1)};
   remaining-=fadeFrames*fadeDelay;
  }
 }
 return null;
}
export function sequenceSize(first,limit){
 const scale=Math.min(1,limit/Math.max(first.width,first.height));
 return [Math.max(1,Math.round(first.width*scale)),Math.max(1,Math.round(first.height*scale))];
}
export function moveFrame(frames,from,to){
 const copy=[...frames];copy.splice(to,0,copy.splice(from,1)[0]);return copy;
}
export function initPNGEditor(desktop,canOpen,pauseMain){
 const $=id=>document.getElementById("png-"+id);
 const dialog=$("editor"),canvas=$("canvas"),ctx=canvas.getContext("2d");
 let frames=[],busy=false,position=0,request=0,started=null;
 const status=msg=>$("status").textContent=msg;
 const seconds=n=>(n/100).toLocaleString("nl-NL",{minimumFractionDigits:1,maximumFractionDigits:2});
 function pause(){
  cancelAnimationFrame(request);started=null;$("play").textContent="▶ Afspelen";
 }
 function open(){
  if(!canOpen())return false;
  if(!dialog.open){pauseMain();dialog.showModal();render();}
  return true;
 }
 function drawImage(image,alpha){
  ctx.globalAlpha=alpha;
  ctx.fillStyle="#fff";ctx.fillRect(0,0,canvas.width,canvas.height);
  const scale=Math.min(canvas.width/image.naturalWidth,canvas.height/image.naturalHeight);
  const w=Math.max(1,Math.round(image.naturalWidth*scale)),h=Math.max(1,Math.round(image.naturalHeight*scale));
  ctx.imageSmoothingEnabled=false;
  ctx.drawImage(image,Math.floor((canvas.width-w)/2),Math.floor((canvas.height-h)/2),w,h);
  ctx.globalAlpha=1;
 }
 // Draw the two fully opaque fitted canvases, then blend once, including
 // transparent source pixels and white margins.
 const blend=document.createElement("canvas"),blendCtx=blend.getContext("2d");
 function draw(){
  const total=sequenceDuration(frames);
  position=Math.min(position,total);
  $("position").value=position;
  $("time").textContent=seconds(position)+" / "+seconds(total)+" s";
  const current=sequenceAt(frames,position);
  if(!current)return;
  drawImage(frames[current.index].image,1);
  if(current.alpha){
   const image=frames[current.index+1].image;
   blend.width=canvas.width;blend.height=canvas.height;
   blendCtx.fillStyle="#fff";blendCtx.fillRect(0,0,blend.width,blend.height);
   const ratio=Math.min(blend.width/image.naturalWidth,blend.height/image.naturalHeight);
   const w=Math.max(1,Math.round(image.naturalWidth*ratio)),h=Math.max(1,Math.round(image.naturalHeight*ratio));
   blendCtx.imageSmoothingEnabled=false;
   blendCtx.drawImage(image,Math.floor((blend.width-w)/2),Math.floor((blend.height-h)/2),w,h);
   ctx.globalAlpha=current.alpha;ctx.drawImage(blend,0,0);ctx.globalAlpha=1;
  }
 }
 function update(){
  const total=sequenceDuration(frames);
  $("empty").hidden=!!frames.length;canvas.hidden=!frames.length;
  if(frames.length){
   const [w,h]=sequenceSize(frames[0],Number($("limit").value));
   if(canvas.width!==w||canvas.height!==h){canvas.width=w;canvas.height=h}
   $("dimensions").textContent=w+" × "+h+" px";
  }else $("dimensions").textContent="—";
  $("position").max=total;
  for(const id of ["clear","play","position","export"])$(id).disabled=busy||!frames.length;
  for(const id of ["add","close","limit","loop"])$(id).disabled=busy;
  draw();
 }
 function edit(){
  pause();position=0;status("Wijzigingen nog niet geëxporteerd.");render();
 }
 function reorder(from,to){
  if(busy||from===to||from<0||to<0||to>=frames.length)return;
  frames=moveFrame(frames,from,to);edit();
 }
 function render(){
  $("list").replaceChildren(...frames.map((frame,i)=>{
   const row=document.createElement("article");row.className="png-row";row.dataset.index=i;
   const handle=document.createElement("button");handle.type="button";handle.className="png-handle";handle.textContent="⠿";handle.title="Sleep om de volgorde te wijzigen";
   handle.setAttribute("aria-label","Verplaats "+frame.name);handle.disabled=busy;
   handle.addEventListener("pointerdown",e=>{
    if(busy||e.button!==0)return;
    handle.setPointerCapture(e.pointerId);row.classList.add("png-dragging");
   });
   handle.addEventListener("pointermove",e=>{
    if(!handle.hasPointerCapture(e.pointerId))return;
    const target=document.elementFromPoint(e.clientX,e.clientY)?.closest(".png-row");
    for(const item of $("list").children)item.classList.toggle("png-target",item===target&&item!==row);
   });
   const finish=e=>{
    const target=document.elementFromPoint(e.clientX,e.clientY)?.closest(".png-row");
    for(const item of $("list").children)item.classList.remove("png-target","png-dragging");
    if(e.type==="pointerup"&&target)reorder(i,Number(target.dataset.index));
   };
   handle.addEventListener("pointerup",finish);handle.addEventListener("pointercancel",finish);
   const thumb=frame.image.cloneNode();thumb.alt="";thumb.draggable=false;
   const name=document.createElement("strong");name.textContent=frame.name;name.title=frame.name;
   const details=document.createElement("div");details.className="png-row-details";details.append(name);
   const duration=document.createElement("input");duration.type="number";duration.min=".1";duration.max="30";duration.step=".1";duration.value=frame.duration/100;duration.disabled=busy;
   const durationLabel=document.createElement("label");durationLabel.textContent="Duur (s) ";durationLabel.append(duration);
   duration.addEventListener("change",()=>{
    if(!duration.checkValidity()||!duration.value){duration.value=frame.duration/100;return}
    frame.duration=Math.round(Number(duration.value)*100);pause();position=0;status("Wijzigingen nog niet geëxporteerd.");update();
   });
   const transition=document.createElement("select");transition.add(new Option("Geen","none"));transition.add(new Option("Vervagen · 0,3 s","fade"));
   transition.value=frame.fade&&i<frames.length-1?"fade":"none";transition.disabled=busy||i===frames.length-1;
   const transitionLabel=document.createElement("label");transitionLabel.textContent="Naar volgend ";transitionLabel.append(transition);
   transition.addEventListener("change",()=>{frame.fade=transition.value==="fade";edit()});
   details.append(durationLabel,transitionLabel);
   const buttons=document.createElement("div");buttons.className="png-row-buttons";
   function button(label,title,disabled,click){const b=document.createElement("button");b.textContent=label;b.title=title;b.setAttribute("aria-label",title);b.disabled=busy||disabled;b.onclick=click;return b;}
   buttons.append(button("↑","Omhoog",i===0,()=>reorder(i,i-1)),button("↓","Omlaag",i===frames.length-1,()=>reorder(i,i+1)),button("×","Verwijder "+frame.name,false,async()=>{
    pause();busy=true;render();
    try{await desktop.RemovePNG(frame.url);frames=frames.filter(f=>f!==frame);position=0;status("Beeld verwijderd.")}
    catch(e){status(String(e))}
    finally{busy=false;render()}
   }));
   row.append(handle,thumb,details,buttons);return row;
  }));
  update();
 }
 async function add(getSources){
  if(busy||!open())return;
  pause();busy=true;render();status("Beelden laden…");
  try{
   const sources=await getSources();
   if(!sources?.length){status("Geen beelden toegevoegd.");return}
   const loaded=await Promise.allSettled(sources.map(async source=>{
    const image=new Image();image.src=source.url;await image.decode();
    return {...source,image,duration:50,fade:false};
   }));
   for(let i=0;i<loaded.length;i++){
    if(loaded[i].status==="fulfilled")frames.push(loaded[i].value);
    else await desktop.RemovePNG(sources[i].url);
   }
   position=0;status(loaded.some(r=>r.status==="rejected")?"Sommige PNG’s konden niet worden geladen.":"Beelden toegevoegd.");
  }catch(e){status(e?.message??String(e))}
  finally{busy=false;render()}
 }
 function tick(now){
  if(started===null)return;
  const total=sequenceDuration(frames),elapsed=Math.floor((now-started)/10);
  if(elapsed>=total&&!$("loop").checked){position=total;pause();draw();return}
  position=elapsed%total;draw();request=requestAnimationFrame(tick);
 }
 $("play").onclick=()=>{
  if(started!==null){pause();return}
  if(position>=sequenceDuration(frames))position=0;
  started=performance.now()-position*10;$("play").textContent="Ⅱ Pauzeren";request=requestAnimationFrame(tick);
 };
 $("position").oninput=()=>{pause();position=Number($("position").value);draw()};
 $("limit").onchange=edit;$("loop").onchange=edit;
 $("open").disabled=!desktop;
 $("open").onclick=open;
 $("close").onclick=()=>dialog.close();
 dialog.addEventListener("cancel",e=>{if(busy)e.preventDefault()});
 dialog.addEventListener("close",pause);
 $("add").onclick=()=>add(()=>desktop.OpenPNGs());
 $("clear").onclick=async()=>{
  pause();busy=true;render();
  try{await desktop.ClearPNGs();frames=[];position=0;status("Beelden gewist.")}
  catch(e){status(String(e))}
  finally{busy=false;render()}
 };
 $("export").onclick=async()=>{
  pause();busy=true;render();status("GIF exporteren…");
  try{
   const result=await desktop.ExportPNGAnimation(frames.map(({url,duration,fade})=>({url,duration,fade})),Number($("limit").value),$("loop").checked);
   status(result?result.name+" · "+result.size.toLocaleString("nl-NL")+" bytes ("+(result.size/1048576).toFixed(2)+" MB)":"Export geannuleerd.");
  }catch(e){status(e?.message??String(e))}
  finally{busy=false;render()}
 };
 window.runtime?.OnFileDrop?.((_x,_y,paths)=>{
  if(paths?.length&&paths.every(path=>/\.png$/i.test(path)))add(()=>desktop.ImportPNGs(paths));
  else if(dialog.open)status("Sleep alleen PNG-bestanden.");
 },false);
}

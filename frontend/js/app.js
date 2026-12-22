import {initPNGEditor} from "./png-sequence.js";
import {defaults,validate,timecode,clipLabel,minTrimDuration,validTrim,sourceClips,splitClips,nextClip,maxClips} from "./project.js";
import {defaultGIFTransform,gifFields,gifFrameAt,gifTransformAt,maxGIFKeyframes,montageTime,sourceTimeAtMontage} from "./gif.js";
import {guides} from "./guides.js";
const $=id=>document.getElementById(id);
let project=defaults(),url=null,busy=false;
let savedProject=JSON.stringify(project);
let selectedClip=0,pendingField=null,gifSource=null,gifField=null,gifFrameURL="",selectedGIFKey=null;
let gifPreviewStart=null,gifPreviewTime=0,gifPreviewRequest=0;
const undoStack=[];
let copiedGIFTransform=null;
const desktop=window.go?.main?.App;
let video=$("video");
const stage=$("stage"), videoLayer=$("video-layer");
$("preview-zoom").addEventListener("change",event=>{
 const viewport=stage.closest(".stage-wrap");
 const {clientWidth,clientHeight,scrollWidth,scrollHeight,scrollLeft,scrollTop}=viewport;
 const relativeCenter=(offset,visible,total)=>total>visible?(offset+visible/2)/total:.5;
 const x=relativeCenter(scrollLeft,clientWidth,scrollWidth);
 const y=relativeCenter(scrollTop,clientHeight,scrollHeight);
 stage.style.setProperty("--preview-zoom",Number(event.target.value)/100);
 viewport.scrollLeft=x*viewport.scrollWidth-viewport.clientWidth/2;
 viewport.scrollTop=y*viewport.scrollHeight-viewport.clientHeight/2;
});
const fields=["format","background","scale","x","y","speed","overlay"];
for(const [id,{label}] of Object.entries(guides)){
 $("overlay").add(new Option(label,id));
}
$("capture").hidden=!desktop;
$("capture").addEventListener("click",async ()=>{
 try{await desktop.OpenCapturePage()}
 catch(err){notify(err?.message??String(err))}
});
$("guide-source").addEventListener("click",()=>{
 const source=guides[project.overlay].source;
 if(desktop)window.runtime.BrowserOpenURL(source);
 else window.open(source,"_blank","noopener");
});
function remember(){
 undoStack.push(structuredClone(project));
 if(undoStack.length>100)undoStack.shift();
}
function undo(){
 if(!undoStack.length)return;
 project=undoStack.pop();
 selectedGIFKey=null;
 selectedClip=Math.min(selectedClip,Math.max(0,project.clips.length-1));
 render();
 notify("Bewerking ongedaan gemaakt");
}
$("undo").addEventListener("click",undo);
window.addEventListener("keydown",event=>{
 if(!document.querySelector("dialog[open]")&&(event.ctrlKey||event.metaKey)&&!event.shiftKey&&event.key.toLowerCase()==="z"){
  event.preventDefault();
  undo();
 }
});
function notify(text){$("status").textContent=text}
function canExport(){
 return !!desktop&&!busy&&(!!url||(!project.media&&linkedGIF()))&&(!project.gif||linkedGIF());
}
function updateExportControls(){
 const asGIF=$("export-format").value==="gif";
 $("export-loop-label").hidden=!asGIF;
 $("export-format").disabled=busy||!desktop;
 $("export-loop").disabled=busy;
 $("export").disabled=!canExport();
 $("export").textContent=asGIF?"GIF exporteren":"MP4 exporteren";
}
$("export-format").addEventListener("change",updateExportControls);
function setBusy(value){
 busy=value;
 $("import").disabled=value;
 $("load").disabled=value;
 $("new-project").disabled=value;
 $("save").disabled=value;
 $("gif-import").disabled=value||(!desktop&&!window.ImageDecoder);
 $("png-open").disabled=value||!desktop;
 renderGIF();
 updateExportControls();
}
function render(){
 updateExportControls();
 stage.className="stage ratio-"+project.format.replace(":","-");
 stage.style.background=project.background;
 $("background-label").textContent=project.background;
 const speed=$("speed");
 if(!Array.from(speed.options).some(option=>Number(option.value)===project.speed)){
  speed.add(new Option(project.speed+"×",project.speed));
 }
 for(const key of fields)$(key).value=project[key];
 for(const key of ["scale","x","y"])$(key+"-value").textContent=project[key]+(key==="scale"?"%":"%");
 $("safe-toggle").checked=project.safe;
 const guide=guides[project.overlay];
 const matching=!guide.format||guide.format===project.format;
 $("safe").style.inset=(matching?guide:guides.general).inset.map(value=>value+"%").join(" ");
 $("safe").classList.toggle("hidden",!project.safe);
 $("guide-source").hidden=!guide.source;
 video.style.transform="translate("+project.x+"%, "+project.y+"%) scale("+(project.scale/100)+")";
 $("clipname").textContent=url?project.media?.name:(project.gif?.media.name??project.media?.name??"Geen media");
 $("clip").textContent=project.media?clipLabel(project.media.name):"Video-track · importeer een opname";
 $("clip").classList.toggle("empty",!project.media);
 video.playbackRate=project.speed;
 const clips=sourceClips(project,video.duration);
 const {duration,standalone}=positionGIF(clips);
 $("duration").textContent=duration?trimTime(duration)+(standalone?" GIF":" montage"):"00:00";
 for(const id of ["track","trim-start","trim-end","split","remove-clip","trim-reset"])$(id).hidden=standalone;
 $("video-track-label").hidden=standalone;
 $("gif-track-label").textContent=standalone?"Track 1 · GIF":"Track 2 · GIF";
 renderTrim(clips);
 renderGIF(clips);
}
function resetMedia(){
 const previous=video;
 previous.pause();
 previous.removeAttribute("src");
 previous.load();
 video=previous.cloneNode(false);
 video.style.display="none";
 previous.replaceWith(video);
 if(url?.startsWith("blob:"))URL.revokeObjectURL(url);
 url=null;
 showPlaybackState(false);
}
function setMedia({name,size,type,linkId},sourceURL){
 resetGIFPreview();
 if(project.media?.name!==name||(Number.isFinite(project.media.size)&&project.media.size!==size)){
  project.trimStart=0;
  project.trimEnd=null;
  project.clips=[];
 }
 undoStack.length=0;
 selectedClip=0;
 if(url)resetMedia();
 url=sourceURL;
 video.src=url;
 video.style.display="block";
 $("placeholder").hidden=true;
 project.media={name,size,type,...(linkId?{linkId}:{})};
 notify(desktop&&!linkId?"Media geïmporteerd · koppeling bewaren is niet gelukt":"Media geïmporteerd");
 render();
}
$("import").addEventListener("click",async ()=>{
 if(!desktop){$("file").click();return}
 const previousStatus=$("status").textContent;
 setBusy(true);
 notify("Video openen…");
 try{
  const source=await desktop.OpenVideo();
  if(source)setMedia(source,source.url);
  else notify(previousStatus);
 }catch(err){notify(err?.message??String(err))}
 finally{setBusy(false)}
});
$("file").addEventListener("change",e=>{
 const input=e.currentTarget;
 const file=input.files[0];
 input.value="";
 if(!file||!file.type.startsWith("video/")){notify("Kies een videobestand");return}
 setMedia(file,URL.createObjectURL(file));
});
$("export").addEventListener("click",async ()=>{
 if(!canExport())return;
 const asGIF=$("export-format").value==="gif";
 const format=asGIF?"GIF":"MP4";
 const loop=$("export-loop").checked;
 const settings={sourceURL:url??"",gifURL:project.gif?gifSource?.url??"":"",project};
 setBusy(true);
 notify(format+" exporteren…");
 try{
  const name=asGIF?await desktop.ExportGIF(settings,loop):await desktop.ExportMP4(settings);
  notify(name?format+" opgeslagen: "+name:"Export geannuleerd");
 }catch(err){notify(err?.message??String(err))}
 finally{setBusy(false)}
});
for(const key of fields){
 $(key).addEventListener("input",event=>{
  if(pendingField!==key){remember();pendingField=key}
  project[key]=["scale","x","y","speed"].includes(key)?Number(event.target.value):event.target.value;
  const format=guides[project.overlay].format;
  if(key==="overlay"&&format){project.format=format;project.safe=true}
  if(key==="format"&&format&&format!==project.format)project.overlay="general";
  render();
 });
 $(key).addEventListener("change",()=>{pendingField=null});
}
$("safe-toggle").addEventListener("change",event=>{remember();project.safe=event.target.checked;render()});
$("reset").addEventListener("click",()=>{remember();project.scale=80;project.x=0;project.y=0;render()});
function trimTime(seconds){
 const milliseconds=Math.round(seconds*1000);
 const tenths=Math.floor(milliseconds/100)%10;
 return timecode(milliseconds/1000)+"."+tenths;
}
function renderTrim(clips){
 const ready=Boolean(url)&&Number.isFinite(video.duration)&&video.duration>=minTrimDuration&&clips.length>0;
 const edited=project.trimStart>0||project.trimEnd!==null||project.clips.length>0;
 $("trim-start").disabled=!ready;
 $("trim-end").disabled=!ready;
 $("split").disabled=!ready||clips.length>=maxClips;
 $("remove-clip").disabled=!ready||clips.length<2;
 $("trim-reset").disabled=!ready||!edited;
 $("undo").disabled=!undoStack.length;
 const clip=clips[selectedClip];
 $("trim-range").textContent=ready&&edited&&clip?trimTime(clip.start)+" – "+trimTime(clip.end):"";
 $("segments").hidden=!ready;
 $("clip").hidden=ready;
 if(ready)renderSegments(clips);
}
function renderSegments(clips){
 const buttons=clips.map(({start,end},i)=>{
  const button=document.createElement("button");
  button.className="segment";
  button.style.left=(start/video.duration*100)+"%";
  button.style.width=((end-start)/video.duration*100)+"%";
  button.textContent=clips.length===1?clipLabel(project.media.name):"Clip "+(i+1);
  button.title=trimTime(start)+" – "+trimTime(end);
  button.setAttribute("aria-pressed",String(i===selectedClip));
  button.addEventListener("click",()=>{
   selectedClip=i;
   video.currentTime=start;
   render();
  });
  return button;
 });
 $("segments").replaceChildren(...buttons);
}
function setTrim(start,end){
 const limit=end??video.duration;
 const previous=project.clips[selectedClip-1];
 const next=project.clips[selectedClip+1];
 if(!validTrim(start,limit)||limit>video.duration||(previous&&start<previous.end)||(next&&limit>next.start)){
  notify("Kies geldige grenzen binnen de bron, zonder andere clips te overlappen");
  return;
 }
 remember();
 if(project.clips.length){
  project.clips[selectedClip]={start,end:limit};
 }else{
  project.trimStart=start;
  project.trimEnd=end;
 }
 render();
 notify("Trimbereik ingesteld");
}
$("trim-start").addEventListener("click",()=>setTrim(video.currentTime,project.clips[selectedClip]?.end??project.trimEnd));
$("trim-end").addEventListener("click",()=>setTrim(project.clips[selectedClip]?.start??project.trimStart,video.currentTime));
$("trim-reset").addEventListener("click",()=>{
 remember();
 project.trimStart=0;
 project.trimEnd=null;
 project.clips=[];
 selectedClip=0;
 render();
 notify("Oorspronkelijk bereik hersteld");
});
$("split").addEventListener("click",()=>{
 const result=splitClips(sourceClips(project,video.duration),video.currentTime);
 if(!result){notify("Zet de afspeelkop binnen een clip om te splitsen");return}
 remember();
 project.clips=result.clips;
 project.trimStart=0;
 project.trimEnd=null;
 selectedClip=result.index;
 render();
 notify("Clip gesplitst");
});
$("remove-clip").addEventListener("click",()=>{
 if(project.clips.length<2)return;
 remember();
 project.clips.splice(selectedClip,1);
 selectedClip=Math.min(selectedClip,project.clips.length-1);
 video.currentTime=project.clips[selectedClip].start;
 render();
 notify("Clip uit montage verwijderd");
});
function showPlaybackState(playing){
 $("play").textContent=playing?"Ⅱ":"▶";
 $("play").setAttribute("aria-label",playing?"Pauzeren":"Afspelen");
}
function pauseGIFPreview(){
 cancelAnimationFrame(gifPreviewRequest);
 gifPreviewRequest=0;
 gifPreviewStart=null;
}
function resetGIFPreview(){
 pauseGIFPreview();
 gifPreviewTime=0;
}
function pauseTimeline(){
 if(gifPreviewStart!==null){
  pauseGIFPreview();
  showPlaybackState(false);
 }
 video.pause();
}
function gifPreviewFrame(now){
 const {standalone,duration}=positionGIF();
 if(gifPreviewStart===null||!standalone)return;
 gifPreviewTime=(Math.max(0,now-gifPreviewStart)/1000)%duration;
 drawGIF();
 gifPreviewRequest=requestAnimationFrame(gifPreviewFrame);
}
$("play").addEventListener("click",()=>{
 const clips=sourceClips(project,video.duration);
 if(!url||!clips.length){
  const {standalone,duration}=positionGIF(clips);
  if(!standalone)return;
  if(gifPreviewStart!==null){pauseTimeline();drawGIF(clips);return}
  selectedGIFKey=null;
  if(gifPreviewTime>=duration)gifPreviewTime=0;
  renderGIF(clips);
  gifPreviewStart=performance.now()-gifPreviewTime*1000;
  showPlaybackState(true);
  gifPreviewRequest=requestAnimationFrame(gifPreviewFrame);
  return;
 }
 if(!video.paused){video.pause();return}
 const clip=nextClip(clips,video.currentTime)??clips[0];
 if(video.currentTime<clip.start||video.currentTime>=clip.end)video.currentTime=clip.start;
 video.play().catch(()=>notify("Video kan niet worden afgespeeld"));
});
function advancePlayback(){
 if(video.paused||video.seeking)return;
 const clips=sourceClips(project,video.duration);
 const clip=nextClip(clips,video.currentTime);
 if(clip){
  if(video.currentTime<clip.start)video.currentTime=clip.start;
 }else if(clips.length){
  video.pause();
  video.currentTime=clips.at(-1).end;
 }
}
function playbackFrame(){
 if(video.paused)return;
 advancePlayback();
 drawGIF();
 requestAnimationFrame(playbackFrame);
}
videoLayer.addEventListener("play",()=>{
 showPlaybackState(true);
 requestAnimationFrame(playbackFrame);
},true);
videoLayer.addEventListener("pause",()=>showPlaybackState(false),true);
videoLayer.addEventListener("loadedmetadata",()=>{
 resetGIFPreview();
 showPlaybackState(!video.paused);
 const end=Math.min(project.trimEnd??video.duration,video.duration);
 if(project.clips.length){
  project.clips=project.clips
   .map(clip=>({...clip,end:Math.min(clip.end,video.duration)}))
   .filter(clip=>validTrim(clip.start,clip.end));
  selectedClip=0;
 }
 if((project.trimStart>0||project.trimEnd!==null)&&!validTrim(project.trimStart,end)){
  project.trimStart=0;
  project.trimEnd=null;
  notify("Trimbereik gewist: de video is korter dan het ingestelde bereik");
 }else if(project.trimEnd!==null){
  project.trimEnd=end;
 }
 const start=project.clips[0]?.start??project.trimStart;
 if(start>0)video.currentTime=start;
 render();
 updateClock();
},true);
videoLayer.addEventListener("error",()=>notify("Videoformaat niet ondersteund in deze WebView"),true);
function updateClock(){
 const duration=Number.isFinite(video.duration)?video.duration:0;
 const currentTime=duration?video.currentTime:0;
 $("clock").textContent=timecode(currentTime)+" / "+timecode(duration);
 $("scrubber").value=duration?(currentTime/duration)*100:0;
 drawGIF();
}
videoLayer.addEventListener("timeupdate",()=>{
 advancePlayback();
 updateClock();
},true);
videoLayer.addEventListener("seeking",updateClock,true);
videoLayer.addEventListener("seeked",updateClock,true);
$("scrubber").addEventListener("input",e=>{
 const fraction=Number(e.target.value)/100;
 selectedGIFKey=null;
 const position=positionGIF();
 if(position.standalone)seekGIFTimeline(fraction*position.duration);
 else if(Number.isFinite(video.duration)){
  video.currentTime=fraction*video.duration;
  renderGIF();
 }
});
for(const [id,delta] of [["back",-5],["forward",5]])$(id).addEventListener("click",()=>{
 const position=positionGIF();
 if(position.standalone)seekGIFTimeline(position.current+delta);
 else if(Number.isFinite(video.duration))video.currentTime=Math.max(0,Math.min(video.duration,video.currentTime+delta));
});
async function activateProject(next){
 pauseTimeline();
 if(desktop){await desktop.ClearVideo();await desktop.ClearGIF()}
 releaseBrowserGIF();
 gifSource=null;
 gifFrameURL="";
 $("gif-frame").removeAttribute("src");
 $("gif-markers").replaceChildren();
 resetGIFPreview();
 selectedGIFKey=null;
 copiedGIFTransform=null;
 gifField=null;
 pendingField=null;
 selectedClip=0;
 undoStack.length=0;
 if(url)resetMedia();
 project=next;
 savedProject=JSON.stringify(project);
 render();
 updateClock();
}
async function startNewProject(){
 if(busy)return;
 setBusy(true);
 try{
  await activateProject(defaults());
  notify("Nieuw project gestart · importeer een video of GIF");
 }catch(err){notify(err?.message??String(err))}
 finally{setBusy(false)}
}
$("new-project").addEventListener("click",()=>{
 if(JSON.stringify(project)===savedProject)void startNewProject();
 else $("new-project-confirm").showModal();
});
$("discard-project").addEventListener("click",()=>{
 $("new-project-confirm").close();
 void startNewProject();
});
$("save").addEventListener("click",()=>{
 const blob=new Blob([JSON.stringify(project,null,2)],{type:"application/json"});
 const a=document.createElement("a");a.href=URL.createObjectURL(blob);a.download="videolab-project.json";a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000);
 savedProject=JSON.stringify(project);
 notify("Projectinstellingen opgeslagen; bewaar de bronbestanden apart");
});
$("load").addEventListener("click",()=>$("project-file").click());
$("project-file").addEventListener("change",async e=>{
 const file=e.target.files[0];if(!file)return;
 setBusy(true);
 try{
  const loaded=validate(JSON.parse(await file.text()));
  await activateProject(loaded);
  const missing=[];
  async function restore(media,method,apply){
   if(!media)return;
   try{
    if(media.linkId&&typeof desktop?.[method]==="function"){
     const source=await desktop[method](media);
     if(source){apply(source);return}
    }
   }catch{/* Leave the saved reference intact so the user can relink it. */}
   missing.push(media.name);
  }
  await restore(loaded.media,"RelinkVideo",source=>setMedia(source,source.url));
  await restore(loaded.gif?.media,"RelinkGIF",setGIF);
  savedProject=JSON.stringify(project);
  notify(missing.length?"Project geopend — koppel opnieuw: "+missing.join(", "):"Project geopend");
 }
 catch(err){notify(err?.message??String(err))}
 finally{e.target.value="";setBusy(false)}
});
function linkedGIF(){
 const media=project.gif?.media;
 return !!(gifSource&&media&&gifSource.name===media.name&&(media.size===undefined||gifSource.size===media.size));
}
function releaseBrowserGIF(){
 for(const frame of gifSource?.frames??[])URL.revokeObjectURL(frame);
}
function setGIF(source){
 resetGIFPreview();
 const previous=project.gif;
 releaseBrowserGIF();
 gifSource=source;
 const keyframes=previous?.keyframes??[];
 const {name,size,type,linkId}=source;
 const transform=previous?Object.fromEntries(gifFields.map(k=>[k,previous[k]])):defaultGIFTransform();
 project.gif={media:{name,size,type,...(linkId?{linkId}:{})},...transform,keyframes};
 undoStack.length=0;
 selectedGIFKey=null;
 render();
 const hint=desktop&&!linkId?" · koppeling bewaren is niet gelukt":positionGIF().standalone?" · druk op ▶ of kies een plek op de tijdlijn":"";
 notify("GIF gekoppeld: "+name+hint);
}
async function openGIF(){
 if(!desktop){$("gif-file").click();return}
 setBusy(true);
 try{
  const source=await desktop.OpenGIF();
  if(source)setGIF(source);
 }catch(err){notify(err?.message??String(err))}
 finally{setBusy(false)}
}
$("gif-import").addEventListener("click",openGIF);
$("gif-replace").addEventListener("click",openGIF);
$("gif-import").disabled=!desktop&&!window.ImageDecoder;
$("gif-file").addEventListener("change",async e=>{
 const file=e.target.files[0];e.target.value="";
 if(!file||!window.ImageDecoder)return;
 const frames=[];
 let decoder;
 setBusy(true);
 try{
  if(file.size>20*1024*1024)throw Error("Kies een GIF van maximaal 20 MB");
  decoder=new ImageDecoder({data:file.stream(),type:"image/gif"});
  await decoder.tracks.ready;
  await decoder.completed;
  const count=decoder.tracks.selectedTrack.frameCount;
  if(count<1||count>600)throw Error("Een GIF kan maximaal 600 frames bevatten");
  const frameEnds=[];
  const canvas=document.createElement("canvas");
  const c=canvas.getContext("2d");
  let time=0;
  for(let i=0;i<count;i++){
   const {image}=await decoder.decode({frameIndex:i});
   try{
    const w=image.displayWidth,h=image.displayHeight;
    if(w>2048||h>2048||w*h*count>80_000_000)throw Error("GIF is te groot voor de preview");
    canvas.width=w;canvas.height=h;
    c.drawImage(image,0,0);
    const png=await new Promise(resolve=>canvas.toBlob(resolve));
    if(!png)throw Error("GIF-frame kon niet worden gemaakt");
    frames.push(URL.createObjectURL(png));
    const duration=(image.duration??0)/1e6;
    time+=duration<0.02?0.1:duration;
    frameEnds.push(time);
   }finally{image.close()}
  }
  setGIF({name:file.name,size:file.size,type:"image/gif",frames,frameEnds});
 }catch(err){
  frames.forEach(frame=>URL.revokeObjectURL(frame));
  notify(err?.message??String(err));
 }finally{decoder?.close();setBusy(false)}
});
$("gif-remove").addEventListener("click",()=>{
 remember();project.gif=null;selectedGIFKey=null;render();
});

function positionGIF(clips=sourceClips(project,video.duration)){
 const videoDuration=clips.reduce((n,clip)=>n+clip.end-clip.start,0)/project.speed;
 if(videoDuration){
  const current=montageTime(clips,video.currentTime,project.speed);
  return {duration:videoDuration,current:Math.min(current,videoDuration),standalone:false};
 }
 const duration=linkedGIF()?gifSource.frameEnds.at(-1):0;
 return {duration,current:Math.min(gifPreviewTime,duration),standalone:duration>0};
}
function seekGIFTimeline(time,selection=null){
 const clips=sourceClips(project,video.duration);
 const {duration,standalone}=positionGIF(clips);
 if(!duration)return;
 pauseTimeline();
 selectedGIFKey=selection;
 if(standalone)gifPreviewTime=Math.max(0,Math.min(time,duration));
 else video.currentTime=sourceTimeAtMontage(clips,time,project.speed);
 renderGIF(clips);
}
$("gif-markers").addEventListener("click",event=>{
 if(busy||event.target.closest(".gif-marker"))return;
 const {duration}=positionGIF();
 const rect=event.currentTarget.getBoundingClientRect();
 if(duration&&rect.width)seekGIFTimeline(Math.max(0,Math.min(1,(event.clientX-rect.left)/rect.width))*duration);
});
function keyAt(time){
 if(!project.gif)return null;
 return project.gif.keyframes.find(k=>Math.abs(k.time-time)<0.001)??null;
}
function activeGIFKey(current){
 // At a cut, keeping a selected marker also lets the user edit/remove it
 // when the source video rounds the seek to the adjacent source frame.
 return project.gif?.keyframes.find(k=>k.time===selectedGIFKey)??keyAt(current);
}
function neighboringGIFKey(direction,current,duration){
 const keys=project.gif?.keyframes.filter(k=>k.time<=duration+0.0005)??[];
 const time=selectedGIFKey??current;
 return direction<0?keys.findLast(k=>k.time<time-0.0005):keys.find(k=>k.time>time+0.0005);
}
for(const [id,direction] of [["gif-prev-key",-1],["gif-next-key",1]]){
 $(id).addEventListener("click",()=>{
  const {current,duration}=positionGIF();
  const key=neighboringGIFKey(direction,current,duration);
  if(!busy&&duration&&key)seekGIFTimeline(key.time,key.time);
 });
}
function addGIFMarkerDrag(button,key){
 let drag=null,moved=false;
 const updatePosition=e=>{
  const delta=e.clientX-drag.x;
  if(!moved&&Math.abs(delta)<4)return;
  moved=true;
  const fraction=Math.max(0,Math.min(1,drag.fraction+delta/drag.width));
  button.style.left=(fraction*100)+"%";
  button.classList.add("dragging");
  return drag.duration*fraction;
 };
 button.addEventListener("pointerdown",e=>{
  if(e.button!==0||busy)return;
  const {duration}=positionGIF();
  const {width}=$("gif-markers").getBoundingClientRect();
  if(!duration||!width)return;
  pauseTimeline();
  moved=false;
  drag={id:e.pointerId,x:e.clientX,width,duration,fraction:Math.min(1,key.time/duration)};
  button.setPointerCapture(e.pointerId);
 });
 button.addEventListener("pointermove",e=>{
  if(drag?.id===e.pointerId)updatePosition(e);
 });
 button.addEventListener("pointerup",e=>{
  if(drag?.id!==e.pointerId)return;
  const time=updatePosition(e);
  drag=null;
  if(moved&&!moveGIFKey(key,time))renderGIF();
 });
 button.addEventListener("pointercancel",()=>{
  if(!drag)return;
  drag=null;
  renderGIF();
 });
 button.addEventListener("click",e=>{
  if(moved){moved=false;e.stopImmediatePropagation()}
 },true);
}
function drawGIF(clips){
 if(!project.gif)return;
 const {current,duration,standalone}=positionGIF(clips);
 $("gif-add-key").disabled=busy||!duration||(!keyAt(current)&&project.gif.keyframes.length>=maxGIFKeyframes);
 const transform=gifTransformAt(project.gif,current);
 $("gif-time").textContent=duration?trimTime(current)+(standalone?" / "+trimTime(duration):" montage"):"Koppel een GIF of video";
 const frame=$("gif-frame");
 if(linkedGIF()){
  const frameTime=standalone?Math.min(current,Math.max(0,duration-0.00001)):current;
  const index=gifFrameAt(gifSource.frameEnds,frameTime);
  if(standalone){
   $("clock").textContent=trimTime(current)+" / "+trimTime(duration);
   $("scrubber").value=current/duration*100;
  }
  const next=gifSource.frames?.[index]??(gifSource.url+(index+1));
  if(gifFrameURL!==next){gifFrameURL=next;frame.src=next}
  frame.style.transform="translate("+transform.x+"%, "+transform.y+"%) scale("+(transform.scale/100)+")";
 }
 if(!gifField){
  const values=video.paused&&gifPreviewStart===null?(activeGIFKey(current)??transform):transform;
  for(const name of gifFields){
   $("gif-"+name).value=values[name];
   $("gif-"+name+"-value").textContent=Math.round(values[name])+"%";
  }
 }
 const key=activeGIFKey(current);
 $("gif-prev-key").disabled=busy||!duration||!neighboringGIFKey(-1,current,duration);
 $("gif-next-key").disabled=busy||!duration||!neighboringGIFKey(1,current,duration);
 const canEditKey=!busy&&!!key&&video.paused&&gifPreviewStart===null;
 const ease=$("gif-ease");
 ease.disabled=!canEditKey;
 if(document.activeElement!==ease)ease.value=canEditKey&&key.ease!=="linear"?(key.ease??""):"";
}
function renderGIF(clips=sourceClips(project,video.duration)){
 const layer=project.gif;
 const connected=linkedGIF();
 $("gif-layer").hidden=!connected;
 $("placeholder").hidden=!!url||connected;
 $("gif-timeline").hidden=$("gif-controls").hidden=!layer;
 if(!connected)resetGIFPreview();
 const {current,duration,standalone}=positionGIF(clips);
 const hasVideo=!!url&&clips.length>0;
 $("scrubber").disabled=busy||(!hasVideo&&!standalone);
 if(!hasVideo)showPlaybackState(gifPreviewStart!==null);
 if(!duration){
  $("clock").textContent="00:00 / 00:00";
  $("scrubber").value=0;
 }
 if(!layer)return;
 $("gif-name").textContent=(connected?"":"Niet gekoppeld: ")+layer.media.name;
 for(const id of ["gif-replace","gif-remove",...gifFields.map(n=>"gif-"+n)])$(id).disabled=busy;
 $("gif-add-key").disabled=busy||!duration||(!keyAt(current)&&layer.keyframes.length>=maxGIFKeyframes);
 $("gif-markers").replaceChildren(...layer.keyframes.map(k=>{
  const button=document.createElement("button");
  button.type="button";button.className="gif-marker";
  button.textContent="◆";
  button.title="Keyframe op "+k.time.toFixed(3)+" s"+(k.time>duration?" (buiten deze montage)":"");
  button.setAttribute("aria-label",button.title);
  button.setAttribute("aria-pressed",String(k.time===selectedGIFKey));
  button.style.left=(duration?Math.min(1,k.time/duration)*100:0)+"%";
  button.disabled=busy||!duration;
  addGIFMarkerDrag(button,k);
  button.addEventListener("click",()=>{
   seekGIFTimeline(k.time,k.time);
  });
  return button;
 }));
 drawGIF(clips);
}
function addGIFKey(time,values){
 const keys=project.gif.keyframes;
 const rounded=Math.round(Math.min(time,86400)*1000)/1000;
 const prev=keyAt(rounded);
 if(prev)Object.assign(prev,values);
 else{
  if(keys.length>=maxGIFKeyframes)return false;
  keys.push({time:rounded,...values});
  keys.sort((a,b)=>a.time-b.time);
 }
 selectedGIFKey=prev?.time??rounded;
 return true;
}
function copyGIFKey(){
 const {current,duration}=positionGIF();
 const key=activeGIFKey(current);
 if(!duration||!key||!video.paused||gifPreviewStart!==null)return false;
 copiedGIFTransform={...Object.fromEntries(gifFields.map(name=>[name,key[name]])),ease:key.ease??""};
 notify("Keyframe gekopieerd. Plak het op de afspeelkop.");
 return true;
}
function pasteGIFKey(){
 const {current,duration}=positionGIF();
 if(!copiedGIFTransform||!project.gif||!duration)return false;
 const time=Math.round(Math.min(current,86400)*1000)/1000;
 const replaced=!!keyAt(time);
 if(!replaced&&project.gif.keyframes.length>=maxGIFKeyframes){
  notify("Maximaal 64 GIF-keyframes");
  return true;
 }
 pauseTimeline();
 remember();
 addGIFKey(time,copiedGIFTransform);
 render();
 notify(replaced?"Keyframe op de afspeelkop vervangen":"Keyframe geplakt op "+time.toFixed(3)+" s");
 return true;
}
$("gif-add-key").addEventListener("click",()=>{
 const {current,duration}=positionGIF();
 if(!project.gif||!duration)return;
 pauseTimeline();
 remember();
 addGIFKey(current,gifTransformAt(project.gif,current));
 render();
});
function moveGIFKey(key,value){
 const time=Math.round(value*1000)/1000;
 const {duration,standalone}=positionGIF();
 const maxTime=standalone?Math.round(duration*1000)/1000:86400;
 if(!Number.isFinite(time)||time<0||time>maxTime||project.gif.keyframes.some(k=>k!==key&&Math.abs(k.time-time)<0.001)){
  notify("Kies een geldige, vrije keyframetijd");
  return false;
 }
 if(key.time!==time){
  remember();
  key.time=time;
  project.gif.keyframes.sort((a,b)=>a.time-b.time);
 }
 if(duration)seekGIFTimeline(time,time);
 else selectedGIFKey=time;
 render();
 return true;
}
$("gif-ease").addEventListener("change",event=>{
 const key=activeGIFKey(positionGIF().current);
 if(busy||!key)return;
 remember();
 const ease=event.currentTarget.value;
 if(ease)key.ease=ease;
 else delete key.ease;
 render();
});
function deleteGIFKey(){
 const {current,duration}=positionGIF();
 const key=activeGIFKey(current);
 if(!duration||!key||!video.paused||gifPreviewStart!==null)return false;
 remember();
 const layer=project.gif;
 layer.keyframes=layer.keyframes.filter(k=>k!==key);
 if(!layer.keyframes.length)for(const name of gifFields)layer[name]=key[name];
 selectedGIFKey=null;
 render();
 notify("Keyframe verwijderd");
 return true;
}
window.addEventListener("keydown",event=>{
 if(event.defaultPrevented||event.isComposing||busy||!project.gif||event.altKey||event.shiftKey)return;
 const focus=document.activeElement;
 if(focus?.matches("input:not([type=range]), textarea, select")||focus?.isContentEditable||focus?.closest("dialog[open]"))return;
 const key=event.key.toLowerCase(), mod=event.ctrlKey||event.metaKey;
 const action=mod?(key==="c"&&window.getSelection()?.isCollapsed!==false?copyGIFKey:key==="v"?pasteGIFKey:null)
  :key==="delete"?deleteGIFKey:null;
 if(action&&!event.repeat&&action())event.preventDefault();
});
for(const name of gifFields){
 const field=$("gif-"+name);
 field.addEventListener("input",()=>{
  if(!project.gif)return;
  const value=Number(field.value);
  const {current}=positionGIF();
  const layer=project.gif;
  if(layer.keyframes.length>=maxGIFKeyframes&&!activeGIFKey(current)){notify("Maximaal 64 GIF-keyframes");renderGIF();return}
  if(!gifField){remember();gifField=name;pauseTimeline()}
  if(layer.keyframes.length){
   const key=activeGIFKey(current);
   if(key)key[name]=value;
   else addGIFKey(current,{...gifTransformAt(layer,current),[name]:value});
  }else layer[name]=value;
  $("gif-"+name+"-value").textContent=value+"%";
  drawGIF();
 });
 field.addEventListener("change",()=>{gifField=null;render()});
}
function clearSelectedGIFKey(){
 if(selectedGIFKey===null)return;
 selectedGIFKey=null;
 renderGIF();
}
videoLayer.addEventListener("play",clearSelectedGIFKey,true);
for(const id of ["back","forward","track","trim-start","trim-end","trim-reset","remove-clip","split","speed"]){
 $(id).addEventListener("click",clearSelectedGIFKey,true);
}
$("speed").addEventListener("change",clearSelectedGIFKey);

render();
initPNGEditor(desktop,()=>!busy&&!document.querySelector("dialog[open]:not(#png-editor)"),pauseTimeline);

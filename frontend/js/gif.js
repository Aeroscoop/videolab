export const maxGIFKeyframes=64;
export const gifFields=["scale","x","y"];
export const defaultGIFTransform=()=>({scale:25,x:0,y:0});

const gifEases=new Set(["","linear","ease-in","ease-out","ease-in-out"]);
function easedRatio(ratio,mode){
 switch(mode){
  case "ease-in":return ratio*ratio;
  case "ease-out":return 1-(1-ratio)*(1-ratio);
  case "ease-in-out":return ratio*ratio*(3-2*ratio);
  default:return ratio;
 }
}
export function validateGIF(layer){
 if(layer===null)return null;
 const valid=v=>v&&Number.isFinite(v.scale)&&v.scale>=5&&v.scale<=500&&
  Number.isFinite(v.x)&&Math.abs(v.x)<=100&&Number.isFinite(v.y)&&Math.abs(v.y)<=100;
 if(!valid(layer)||!layer.media||typeof layer.media.name!=="string"||!layer.media.name||
  (layer.media.size!==undefined&&(!Number.isSafeInteger(layer.media.size)||layer.media.size<0||layer.media.size>20*1024*1024))||
  !Array.isArray(layer.keyframes)||layer.keyframes.length>maxGIFKeyframes||
  layer.keyframes.some((k,i)=>!valid(k)||(k.ease!==undefined&&!gifEases.has(k.ease))||!Number.isFinite(k.time)||k.time<0||k.time>86400||(i>0&&k.time<=layer.keyframes[i-1].time))){
  throw Error("Ongeldige GIF-laag of keyframes");
 }
 return layer;
}

export function montageTime(clips,sourceTime,speed){
 let time=0;
 for(const {start,end} of clips){
  if(sourceTime<=start)break;
  time+=Math.min(sourceTime,end)-start;
  if(sourceTime<end)break;
 }
 return time/speed;
}

export function sourceTimeAtMontage(clips,montage,speed){
 let remaining=Math.max(0,montage*speed);
 for(const {start,end} of clips){
  if(remaining<end-start-1e-8)return start+remaining;
  remaining=Math.max(0,remaining-(end-start));
 }
 return clips.at(-1)?.end??0;
}

export function gifTransformAt(layer,time){
 const keys=layer.keyframes;
 const transform=k=>Object.fromEntries(gifFields.map(name=>[name,k[name]]));
 if(!keys.length)return transform(layer);
 const i=keys.findIndex(k=>k.time>=time);
 if(i===0)return transform(keys[0]);
 if(i<0)return transform(keys.at(-1));
 const a=keys[i-1],b=keys[i],ratio=easedRatio((time-a.time)/(b.time-a.time),a.ease);
 return Object.fromEntries(gifFields.map(name=>[name,a[name]+(b[name]-a[name])*ratio]));
}

export function gifFrameAt(frameEnds,time){
 const total=frameEnds.at(-1);
 let phase=Math.max(0,time)%total;
 if(total-phase<1e-8)phase=0;
 let first=0,last=frameEnds.length-1;
 while(first<last){
  const mid=(first+last)>>1;
  if(frameEnds[mid]<=phase+1e-8)first=mid+1;
  else last=mid;
 }
 return first;
}

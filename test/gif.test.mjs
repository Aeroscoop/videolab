import test from "node:test";
import assert from "node:assert/strict";
import {validateGIF,gifFrameAt,gifTransformAt,montageTime,sourceTimeAtMontage} from "../frontend/js/gif.js";

test("interpolates scale and both coordinates; holds edge values",()=>{
 const layer={scale:10,x:0,y:0,keyframes:[{time:1,scale:20,x:-20,y:10},{time:3,scale:40,x:20,y:-30}]};
 assert.deepEqual(gifTransformAt(layer,0),{scale:20,x:-20,y:10});
 assert.deepEqual(gifTransformAt(layer,2),{scale:30,x:0,y:-10});
 assert.deepEqual(gifTransformAt(layer,4),{scale:40,x:20,y:-30});
});

test("GIF frames loop on montage time and freeze at the same scrub position",()=>{
 const ends=[0.2,0.6];
 assert.equal(gifFrameAt(ends,0),0);
 assert.equal(gifFrameAt(ends,0.199),0);
 assert.equal(gifFrameAt(ends,0.2),1);
 assert.equal(gifFrameAt(ends,0.6),0);
 assert.equal(gifFrameAt(ends,0.9),1);
 assert.equal(gifFrameAt([0.1],0.35),0);
});

test("skips source gaps and accounts for speed when seeking by keyframe",()=>{
 const clips=[{start:1,end:3},{start:5,end:7}];
 assert.equal(montageTime(clips,1,2),0);
 assert.equal(montageTime(clips,4,2),1);
 assert.equal(montageTime(clips,6,2),1.5);
 assert.equal(montageTime(clips,6,0.5),6);
 assert.equal(sourceTimeAtMontage(clips,1,2),5);
 assert.equal(sourceTimeAtMontage(clips,1.5,2),6);
 assert.equal(sourceTimeAtMontage(clips,3,2),7);
});

test("allows a 500% GIF layer and keyframe but rejects higher scales",()=>{
 const layer={media:{name:"overlay.gif"},scale:500,x:0,y:0,keyframes:[{time:0,scale:350,x:0,y:0}]};
 assert.equal(validateGIF(layer),layer);
 assert.throws(()=>validateGIF({...layer,scale:501}));
 assert.throws(()=>validateGIF({...layer,keyframes:[{...layer.keyframes[0],scale:501}]}));
});

test("easing applies from the selected keyframe to the next",()=>{
 const a={time:1,scale:20,x:-20,y:10};
 const b={time:3,scale:100,x:20,y:-30,ease:"ease-out"};
 for(const [ease,scale] of [["linear",40],["ease-in",25],["ease-out",55],["ease-in-out",32.5]]){
  const layer={keyframes:[{...a,ease},b]};
  assert.equal(gifTransformAt(layer,1.5).scale,scale);
  assert.deepEqual(gifTransformAt(layer,1),{scale:20,x:-20,y:10});
  assert.deepEqual(gifTransformAt(layer,3),{scale:100,x:20,y:-30});
 }
 const layer={media:{name:"overlay.gif"},scale:25,x:0,y:0,keyframes:[{...a,ease:"ease-in"},b]};
 assert.deepEqual(validateGIF(JSON.parse(JSON.stringify(layer))),layer);
 assert.throws(()=>validateGIF({...layer,keyframes:[{...a,ease:"custom"},b]}));
});

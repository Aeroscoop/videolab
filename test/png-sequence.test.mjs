import {test} from "node:test";
import assert from "node:assert/strict";
import {sequenceDuration,sequenceAt,sequenceSize,moveFrame} from "../frontend/js/png-sequence.js";

test("reordered PNGs, hard cut, six fade samples, final hold",()=>{
 const a={name:"a",duration:50,fade:true},b={name:"b",duration:50,fade:false},c={name:"c",duration:150,fade:true};
 const frames=moveFrame([a,b,c],1,0);
 assert.deepEqual(frames.map(f=>f.name),["b","a","c"]);
 assert.equal(sequenceDuration(frames),280);
 assert.deepEqual(sequenceAt(frames,49),{index:0,alpha:0});
 assert.deepEqual(sequenceAt(frames,50),{index:1,alpha:0});
 assert.deepEqual(sequenceAt(frames,100),{index:1,alpha:1/7});
 assert.deepEqual(sequenceAt(frames,125),{index:1,alpha:6/7});
 assert.deepEqual(sequenceAt(frames,130),{index:2,alpha:0});
 assert.deepEqual(sequenceAt(frames,280),{index:2,alpha:0});
});
test("first image aspect and no upscale",()=>{
 assert.deepEqual(sequenceSize({width:1920,height:1080},1080),[1080,608]);
 assert.deepEqual(sequenceSize({width:1080,height:1350},1080),[864,1080]);
 assert.deepEqual(sequenceSize({width:64,height:32},1440),[64,32]);
});

/* Copyright (c) 2026 Adam Ousmer. All rights reserved. Proprietary. No license granted. See LICENSE.md.
   Built from web/pets, source 39bc279e2ebe3afb549d6088c11bd9bfa133656b2933787e7f49762cc8d999c9.
   Includes three.js 0.185.1, MIT License, see three.LICENSE. */
var yc="185";var vc=0,Ya=1,bc=2;var Ms=1,Sc=2,Jn=3,Kn=0,qe=1,Ai=2,Ri=0,ws=1,Za=2,$a=3,Ja=4,Mc=5;var jn=100,wc=101,Ec=102,Tc=103,Ac=104,Rc=200,Cc=201,Pc=202,Ic=203,Lc=204,Nc=205,Dc=206,Uc=207,Fc=208,Oc=209,Bc=210,zc=211,kc=212,Gc=213,Hc=214,Vc=0,Wc=1,Xc=2,Ka=3,qc=4,Yc=5,Zc=6,$c=7,Jc=0,Kc=1,jc=2,Si=0,ja=1,Qa=2,to=3,eo=4,io=5,no=6,so=7;var Qn=301,vn=302,_r=303,yr=304,Es=306,Qc=1000,vr=1001,tu=1002,nn=1003,eu=1004;var Ts=1005;var je=1006,br=1007;var bn=1008;var Mi=1009,iu=1010,nu=1011,As=1012,ro=1013,sn=1014,Gi=1015,Hi=1016,ao=1017,oo=1018,ts=1020,su=35902,ru=35899,au=1021,ou=1022,Ci=1023,Sn=1026,Mn=1027,lu=1028,lo=1029,wn=1030,ho=1031;var co=1033,Sr=33776,Mr=33777,wr=33778,Er=33779,uo=35840,fo=35841,po=35842,mo=35843,go=36196,xo=37492,_o=37496,yo=37488,vo=37489,Tr=37490,bo=37491,So=37808,Mo=37809,wo=37810,Eo=37811,To=37812,Ao=37813,Ro=37814,Co=37815,Po=37816,Io=37817,Lo=37818,No=37819,Do=37820,Uo=37821,Fo=36492,Oo=36494,Bo=36495,zo=36283,ko=36284,Ar=36285,Go=36286;var Ho=0,hu=1,En="",cu="srgb",Vo="srgb-linear",Wo="linear",de="srgb";var uu=512,du=513,fu=514,Rr=515,pu=516,mu=517,Cr=518,gu=519;var Xo="300 es",qo=2000;function kf(t){for(let e=t.length-1;e>=0;--e)if(t[e]>=65535)return!0;return!1}function Gf(t){return ArrayBuffer.isView(t)&&!(t instanceof DataView)}function Ss(t){return document.createElementNS("http://www.w3.org/1999/xhtml",t)}function xu(){let t=Ss("canvas");return t.style.display="block",t}var Yh={},$n=null;function Yo(...t){let e="THREE."+t.shift();if($n)$n("log",e,...t);else console.log(e,...t)}function _u(t){let e=t[0];if(typeof e==="string"&&e.startsWith("TSL:")){let i=t[1];if(i&&i.isStackTrace)t[0]+=" "+i.getLocation();else t[1]='Stack trace not available. Enable "THREE.Node.captureStackTrace" to capture stack traces.'}return t}function Pt(...t){t=_u(t);let e="THREE."+t.shift();if($n)$n("warn",e,...t);else{let i=t[0];if(i&&i.isStackTrace)console.warn(i.getError(e));else console.warn(e,...t)}}function Dt(...t){t=_u(t);let e="THREE."+t.shift();if($n)$n("error",e,...t);else{let i=t[0];if(i&&i.isStackTrace)console.error(i.getError(e));else console.error(e,...t)}}function yn(...t){let e=t.join(" ");if(e in Yh)return;Yh[e]=!0,Pt(...t)}function yu(t,e,i){return new Promise(function(n,s){function r(){switch(t.clientWaitSync(e,t.SYNC_FLUSH_COMMANDS_BIT,0)){case t.WAIT_FAILED:s();break;case t.TIMEOUT_EXPIRED:setTimeout(r,i);break;default:n()}}setTimeout(r,i)})}var vu={[0]:1,[2]:6,[4]:7,[3]:5,[1]:0,[6]:2,[7]:4,[5]:3};class Vi{addEventListener(t,e){if(this._listeners===void 0)this._listeners={};let i=this._listeners;if(i[t]===void 0)i[t]=[];if(i[t].indexOf(e)===-1)i[t].push(e)}hasEventListener(t,e){let i=this._listeners;if(i===void 0)return!1;return i[t]!==void 0&&i[t].indexOf(e)!==-1}removeEventListener(t,e){let i=this._listeners;if(i===void 0)return;let n=i[t];if(n!==void 0){let s=n.indexOf(e);if(s!==-1)n.splice(s,1)}}dispatchEvent(t){let e=this._listeners;if(e===void 0)return;let i=e[t.type];if(i!==void 0){t.target=this;let n=i.slice(0);for(let s=0,r=n.length;s<r;s++)n[s].call(this,t);t.target=null}}}var He=["00","01","02","03","04","05","06","07","08","09","0a","0b","0c","0d","0e","0f","10","11","12","13","14","15","16","17","18","19","1a","1b","1c","1d","1e","1f","20","21","22","23","24","25","26","27","28","29","2a","2b","2c","2d","2e","2f","30","31","32","33","34","35","36","37","38","39","3a","3b","3c","3d","3e","3f","40","41","42","43","44","45","46","47","48","49","4a","4b","4c","4d","4e","4f","50","51","52","53","54","55","56","57","58","59","5a","5b","5c","5d","5e","5f","60","61","62","63","64","65","66","67","68","69","6a","6b","6c","6d","6e","6f","70","71","72","73","74","75","76","77","78","79","7a","7b","7c","7d","7e","7f","80","81","82","83","84","85","86","87","88","89","8a","8b","8c","8d","8e","8f","90","91","92","93","94","95","96","97","98","99","9a","9b","9c","9d","9e","9f","a0","a1","a2","a3","a4","a5","a6","a7","a8","a9","aa","ab","ac","ad","ae","af","b0","b1","b2","b3","b4","b5","b6","b7","b8","b9","ba","bb","bc","bd","be","bf","c0","c1","c2","c3","c4","c5","c6","c7","c8","c9","ca","cb","cc","cd","ce","cf","d0","d1","d2","d3","d4","d5","d6","d7","d8","d9","da","db","dc","dd","de","df","e0","e1","e2","e3","e4","e5","e6","e7","e8","e9","ea","eb","ec","ed","ee","ef","f0","f1","f2","f3","f4","f5","f6","f7","f8","f9","fa","fb","fc","fd","fe","ff"];var ya=Math.PI/180,xr=180/Math.PI;function es(){let t=Math.random()*4294967295|0,e=Math.random()*4294967295|0,i=Math.random()*4294967295|0,n=Math.random()*4294967295|0;return(He[t&255]+He[t>>8&255]+He[t>>16&255]+He[t>>24&255]+"-"+He[e&255]+He[e>>8&255]+"-"+He[e>>16&15|64]+He[e>>24&255]+"-"+He[i&63|128]+He[i>>8&255]+"-"+He[i>>16&255]+He[i>>24&255]+He[n&255]+He[n>>8&255]+He[n>>16&255]+He[n>>24&255]).toLowerCase()}function Xt(t,e,i){return Math.max(e,Math.min(i,t))}function Hf(t,e){return(t%e+e)%e}function va(t,e,i){return(1-i)*t+i*e}function gs(t,e){switch(e.constructor){case Float32Array:return t;case Uint32Array:return t/4294967295;case Uint16Array:return t/65535;case Uint8Array:return t/255;case Int32Array:return Math.max(t/2147483647,-1);case Int16Array:return Math.max(t/32767,-1);case Int8Array:return Math.max(t/127,-1);default:throw Error("THREE.MathUtils: Invalid component type.")}}function Ke(t,e){switch(e.constructor){case Float32Array:return t;case Uint32Array:return Math.round(t*4294967295);case Uint16Array:return Math.round(t*65535);case Uint8Array:return Math.round(t*255);case Int32Array:return Math.round(t*2147483647);case Int16Array:return Math.round(t*32767);case Int8Array:return Math.round(t*127);default:throw Error("THREE.MathUtils: Invalid component type.")}}class Ft{static{Ft.prototype.isVector2=!0}constructor(t=0,e=0){this.x=t,this.y=e}get width(){return this.x}set width(t){this.x=t}get height(){return this.y}set height(t){this.y=t}set(t,e){return this.x=t,this.y=e,this}setScalar(t){return this.x=t,this.y=t,this}setX(t){return this.x=t,this}setY(t){return this.y=t,this}setComponent(t,e){switch(t){case 0:this.x=e;break;case 1:this.y=e;break;default:throw Error("THREE.Vector2: index is out of range: "+t)}return this}getComponent(t){switch(t){case 0:return this.x;case 1:return this.y;default:throw Error("THREE.Vector2: index is out of range: "+t)}}clone(){return new this.constructor(this.x,this.y)}copy(t){return this.x=t.x,this.y=t.y,this}add(t){return this.x+=t.x,this.y+=t.y,this}addScalar(t){return this.x+=t,this.y+=t,this}addVectors(t,e){return this.x=t.x+e.x,this.y=t.y+e.y,this}addScaledVector(t,e){return this.x+=t.x*e,this.y+=t.y*e,this}sub(t){return this.x-=t.x,this.y-=t.y,this}subScalar(t){return this.x-=t,this.y-=t,this}subVectors(t,e){return this.x=t.x-e.x,this.y=t.y-e.y,this}multiply(t){return this.x*=t.x,this.y*=t.y,this}multiplyScalar(t){return this.x*=t,this.y*=t,this}divide(t){return this.x/=t.x,this.y/=t.y,this}divideScalar(t){return this.multiplyScalar(1/t)}applyMatrix3(t){let e=this.x,i=this.y,n=t.elements;return this.x=n[0]*e+n[3]*i+n[6],this.y=n[1]*e+n[4]*i+n[7],this}min(t){return this.x=Math.min(this.x,t.x),this.y=Math.min(this.y,t.y),this}max(t){return this.x=Math.max(this.x,t.x),this.y=Math.max(this.y,t.y),this}clamp(t,e){return this.x=Xt(this.x,t.x,e.x),this.y=Xt(this.y,t.y,e.y),this}clampScalar(t,e){return this.x=Xt(this.x,t,e),this.y=Xt(this.y,t,e),this}clampLength(t,e){let i=this.length();return this.divideScalar(i||1).multiplyScalar(Xt(i,t,e))}floor(){return this.x=Math.floor(this.x),this.y=Math.floor(this.y),this}ceil(){return this.x=Math.ceil(this.x),this.y=Math.ceil(this.y),this}round(){return this.x=Math.round(this.x),this.y=Math.round(this.y),this}roundToZero(){return this.x=Math.trunc(this.x),this.y=Math.trunc(this.y),this}negate(){return this.x=-this.x,this.y=-this.y,this}dot(t){return this.x*t.x+this.y*t.y}cross(t){return this.x*t.y-this.y*t.x}lengthSq(){return this.x*this.x+this.y*this.y}length(){return Math.sqrt(this.x*this.x+this.y*this.y)}manhattanLength(){return Math.abs(this.x)+Math.abs(this.y)}normalize(){return this.divideScalar(this.length()||1)}angle(){return Math.atan2(-this.y,-this.x)+Math.PI}angleTo(t){let e=Math.sqrt(this.lengthSq()*t.lengthSq());if(e===0)return Math.PI/2;let i=this.dot(t)/e;return Math.acos(Xt(i,-1,1))}distanceTo(t){return Math.sqrt(this.distanceToSquared(t))}distanceToSquared(t){let e=this.x-t.x,i=this.y-t.y;return e*e+i*i}manhattanDistanceTo(t){return Math.abs(this.x-t.x)+Math.abs(this.y-t.y)}setLength(t){return this.normalize().multiplyScalar(t)}lerp(t,e){return this.x+=(t.x-this.x)*e,this.y+=(t.y-this.y)*e,this}lerpVectors(t,e,i){return this.x=t.x+(e.x-t.x)*i,this.y=t.y+(e.y-t.y)*i,this}equals(t){return t.x===this.x&&t.y===this.y}fromArray(t,e=0){return this.x=t[e],this.y=t[e+1],this}toArray(t=[],e=0){return t[e]=this.x,t[e+1]=this.y,t}fromBufferAttribute(t,e){return this.x=t.getX(e),this.y=t.getY(e),this}rotateAround(t,e){let i=Math.cos(e),n=Math.sin(e),s=this.x-t.x,r=this.y-t.y;return this.x=s*i-r*n+t.x,this.y=s*n+r*i+t.y,this}random(){return this.x=Math.random(),this.y=Math.random(),this}*[Symbol.iterator](){yield this.x,yield this.y}}class ae{constructor(t=0,e=0,i=0,n=1){this.isQuaternion=!0,this._x=t,this._y=e,this._z=i,this._w=n}static slerpFlat(t,e,i,n,s,r,a){let o=i[n+0],l=i[n+1],h=i[n+2],u=i[n+3],d=s[r+0],c=s[r+1],p=s[r+2],y=s[r+3];if(u!==y||o!==d||l!==c||h!==p){let M=o*d+l*c+h*p+u*y;if(M<0)d=-d,c=-c,p=-p,y=-y,M=-M;let m=1-a;if(M<0.9995){let f=Math.acos(M),R=Math.sin(f);m=Math.sin(m*f)/R,a=Math.sin(a*f)/R,o=o*m+d*a,l=l*m+c*a,h=h*m+p*a,u=u*m+y*a}else{o=o*m+d*a,l=l*m+c*a,h=h*m+p*a,u=u*m+y*a;let f=1/Math.sqrt(o*o+l*l+h*h+u*u);o*=f,l*=f,h*=f,u*=f}}t[e]=o,t[e+1]=l,t[e+2]=h,t[e+3]=u}static multiplyQuaternionsFlat(t,e,i,n,s,r){let a=i[n],o=i[n+1],l=i[n+2],h=i[n+3],u=s[r],d=s[r+1],c=s[r+2],p=s[r+3];return t[e]=a*p+h*u+o*c-l*d,t[e+1]=o*p+h*d+l*u-a*c,t[e+2]=l*p+h*c+a*d-o*u,t[e+3]=h*p-a*u-o*d-l*c,t}get x(){return this._x}set x(t){this._x=t,this._onChangeCallback()}get y(){return this._y}set y(t){this._y=t,this._onChangeCallback()}get z(){return this._z}set z(t){this._z=t,this._onChangeCallback()}get w(){return this._w}set w(t){this._w=t,this._onChangeCallback()}set(t,e,i,n){return this._x=t,this._y=e,this._z=i,this._w=n,this._onChangeCallback(),this}clone(){return new this.constructor(this._x,this._y,this._z,this._w)}copy(t){return this._x=t.x,this._y=t.y,this._z=t.z,this._w=t.w,this._onChangeCallback(),this}setFromEuler(t,e=!0){let{_x:i,_y:n,_z:s,_order:r}=t,{cos:a,sin:o}=Math,l=a(i/2),h=a(n/2),u=a(s/2),d=o(i/2),c=o(n/2),p=o(s/2);switch(r){case"XYZ":this._x=d*h*u+l*c*p,this._y=l*c*u-d*h*p,this._z=l*h*p+d*c*u,this._w=l*h*u-d*c*p;break;case"YXZ":this._x=d*h*u+l*c*p,this._y=l*c*u-d*h*p,this._z=l*h*p-d*c*u,this._w=l*h*u+d*c*p;break;case"ZXY":this._x=d*h*u-l*c*p,this._y=l*c*u+d*h*p,this._z=l*h*p+d*c*u,this._w=l*h*u-d*c*p;break;case"ZYX":this._x=d*h*u-l*c*p,this._y=l*c*u+d*h*p,this._z=l*h*p-d*c*u,this._w=l*h*u+d*c*p;break;case"YZX":this._x=d*h*u+l*c*p,this._y=l*c*u+d*h*p,this._z=l*h*p-d*c*u,this._w=l*h*u-d*c*p;break;case"XZY":this._x=d*h*u-l*c*p,this._y=l*c*u-d*h*p,this._z=l*h*p+d*c*u,this._w=l*h*u+d*c*p;break;default:Pt("Quaternion: .setFromEuler() encountered an unknown order: "+r)}if(e===!0)this._onChangeCallback();return this}setFromAxisAngle(t,e){let i=e/2,n=Math.sin(i);return this._x=t.x*n,this._y=t.y*n,this._z=t.z*n,this._w=Math.cos(i),this._onChangeCallback(),this}setFromRotationMatrix(t){let e=t.elements,i=e[0],n=e[4],s=e[8],r=e[1],a=e[5],o=e[9],l=e[2],h=e[6],u=e[10],d=i+a+u;if(d>0){let c=0.5/Math.sqrt(d+1);this._w=0.25/c,this._x=(h-o)*c,this._y=(s-l)*c,this._z=(r-n)*c}else if(i>a&&i>u){let c=2*Math.sqrt(1+i-a-u);this._w=(h-o)/c,this._x=0.25*c,this._y=(n+r)/c,this._z=(s+l)/c}else if(a>u){let c=2*Math.sqrt(1+a-i-u);this._w=(s-l)/c,this._x=(n+r)/c,this._y=0.25*c,this._z=(o+h)/c}else{let c=2*Math.sqrt(1+u-i-a);this._w=(r-n)/c,this._x=(s+l)/c,this._y=(o+h)/c,this._z=0.25*c}return this._onChangeCallback(),this}setFromUnitVectors(t,e){let i=t.dot(e)+1;if(i<0.00000001)if(i=0,Math.abs(t.x)>Math.abs(t.z))this._x=-t.y,this._y=t.x,this._z=0,this._w=i;else this._x=0,this._y=-t.z,this._z=t.y,this._w=i;else this._x=t.y*e.z-t.z*e.y,this._y=t.z*e.x-t.x*e.z,this._z=t.x*e.y-t.y*e.x,this._w=i;return this.normalize()}angleTo(t){return 2*Math.acos(Math.abs(Xt(this.dot(t),-1,1)))}rotateTowards(t,e){let i=this.angleTo(t);if(i===0)return this;let n=Math.min(1,e/i);return this.slerp(t,n),this}identity(){return this.set(0,0,0,1)}invert(){return this.conjugate()}conjugate(){return this._x*=-1,this._y*=-1,this._z*=-1,this._onChangeCallback(),this}dot(t){return this._x*t._x+this._y*t._y+this._z*t._z+this._w*t._w}lengthSq(){return this._x*this._x+this._y*this._y+this._z*this._z+this._w*this._w}length(){return Math.sqrt(this._x*this._x+this._y*this._y+this._z*this._z+this._w*this._w)}normalize(){let t=this.length();if(t===0)this._x=0,this._y=0,this._z=0,this._w=1;else t=1/t,this._x=this._x*t,this._y=this._y*t,this._z=this._z*t,this._w=this._w*t;return this._onChangeCallback(),this}multiply(t){return this.multiplyQuaternions(this,t)}premultiply(t){return this.multiplyQuaternions(t,this)}multiplyQuaternions(t,e){let{_x:i,_y:n,_z:s,_w:r}=t,{_x:a,_y:o,_z:l,_w:h}=e;return this._x=i*h+r*a+n*l-s*o,this._y=n*h+r*o+s*a-i*l,this._z=s*h+r*l+i*o-n*a,this._w=r*h-i*a-n*o-s*l,this._onChangeCallback(),this}slerp(t,e){let{_x:i,_y:n,_z:s,_w:r}=t,a=this.dot(t);if(a<0)i=-i,n=-n,s=-s,r=-r,a=-a;let o=1-e;if(a<0.9995){let l=Math.acos(a),h=Math.sin(l);o=Math.sin(o*l)/h,e=Math.sin(e*l)/h,this._x=this._x*o+i*e,this._y=this._y*o+n*e,this._z=this._z*o+s*e,this._w=this._w*o+r*e,this._onChangeCallback()}else this._x=this._x*o+i*e,this._y=this._y*o+n*e,this._z=this._z*o+s*e,this._w=this._w*o+r*e,this.normalize();return this}slerpQuaternions(t,e,i){return this.copy(t).slerp(e,i)}random(){let t=2*Math.PI*Math.random(),e=2*Math.PI*Math.random(),i=Math.random(),n=Math.sqrt(1-i),s=Math.sqrt(i);return this.set(n*Math.sin(t),n*Math.cos(t),s*Math.sin(e),s*Math.cos(e))}equals(t){return t._x===this._x&&t._y===this._y&&t._z===this._z&&t._w===this._w}fromArray(t,e=0){return this._x=t[e],this._y=t[e+1],this._z=t[e+2],this._w=t[e+3],this._onChangeCallback(),this}toArray(t=[],e=0){return t[e]=this._x,t[e+1]=this._y,t[e+2]=this._z,t[e+3]=this._w,t}fromBufferAttribute(t,e){return this._x=t.getX(e),this._y=t.getY(e),this._z=t.getZ(e),this._w=t.getW(e),this._onChangeCallback(),this}toJSON(){return this.toArray()}_onChange(t){return this._onChangeCallback=t,this}_onChangeCallback(){}*[Symbol.iterator](){yield this._x,yield this._y,yield this._z,yield this._w}}class w{static{w.prototype.isVector3=!0}constructor(t=0,e=0,i=0){this.x=t,this.y=e,this.z=i}set(t,e,i){if(i===void 0)i=this.z;return this.x=t,this.y=e,this.z=i,this}setScalar(t){return this.x=t,this.y=t,this.z=t,this}setX(t){return this.x=t,this}setY(t){return this.y=t,this}setZ(t){return this.z=t,this}setComponent(t,e){switch(t){case 0:this.x=e;break;case 1:this.y=e;break;case 2:this.z=e;break;default:throw Error("THREE.Vector3: index is out of range: "+t)}return this}getComponent(t){switch(t){case 0:return this.x;case 1:return this.y;case 2:return this.z;default:throw Error("THREE.Vector3: index is out of range: "+t)}}clone(){return new this.constructor(this.x,this.y,this.z)}copy(t){return this.x=t.x,this.y=t.y,this.z=t.z,this}add(t){return this.x+=t.x,this.y+=t.y,this.z+=t.z,this}addScalar(t){return this.x+=t,this.y+=t,this.z+=t,this}addVectors(t,e){return this.x=t.x+e.x,this.y=t.y+e.y,this.z=t.z+e.z,this}addScaledVector(t,e){return this.x+=t.x*e,this.y+=t.y*e,this.z+=t.z*e,this}sub(t){return this.x-=t.x,this.y-=t.y,this.z-=t.z,this}subScalar(t){return this.x-=t,this.y-=t,this.z-=t,this}subVectors(t,e){return this.x=t.x-e.x,this.y=t.y-e.y,this.z=t.z-e.z,this}multiply(t){return this.x*=t.x,this.y*=t.y,this.z*=t.z,this}multiplyScalar(t){return this.x*=t,this.y*=t,this.z*=t,this}multiplyVectors(t,e){return this.x=t.x*e.x,this.y=t.y*e.y,this.z=t.z*e.z,this}applyEuler(t){return this.applyQuaternion(Zh.setFromEuler(t))}applyAxisAngle(t,e){return this.applyQuaternion(Zh.setFromAxisAngle(t,e))}applyMatrix3(t){let e=this.x,i=this.y,n=this.z,s=t.elements;return this.x=s[0]*e+s[3]*i+s[6]*n,this.y=s[1]*e+s[4]*i+s[7]*n,this.z=s[2]*e+s[5]*i+s[8]*n,this}applyNormalMatrix(t){return this.applyMatrix3(t).normalize()}applyMatrix4(t){let e=this.x,i=this.y,n=this.z,s=t.elements,r=1/(s[3]*e+s[7]*i+s[11]*n+s[15]);return this.x=(s[0]*e+s[4]*i+s[8]*n+s[12])*r,this.y=(s[1]*e+s[5]*i+s[9]*n+s[13])*r,this.z=(s[2]*e+s[6]*i+s[10]*n+s[14])*r,this}applyQuaternion(t){let e=this.x,i=this.y,n=this.z,{x:s,y:r,z:a,w:o}=t,l=2*(r*n-a*i),h=2*(a*e-s*n),u=2*(s*i-r*e);return this.x=e+o*l+r*u-a*h,this.y=i+o*h+a*l-s*u,this.z=n+o*u+s*h-r*l,this}project(t){return this.applyMatrix4(t.matrixWorldInverse).applyMatrix4(t.projectionMatrix)}unproject(t){return this.applyMatrix4(t.projectionMatrixInverse).applyMatrix4(t.matrixWorld)}transformDirection(t){let e=this.x,i=this.y,n=this.z,s=t.elements;return this.x=s[0]*e+s[4]*i+s[8]*n,this.y=s[1]*e+s[5]*i+s[9]*n,this.z=s[2]*e+s[6]*i+s[10]*n,this.normalize()}divide(t){return this.x/=t.x,this.y/=t.y,this.z/=t.z,this}divideScalar(t){return this.multiplyScalar(1/t)}min(t){return this.x=Math.min(this.x,t.x),this.y=Math.min(this.y,t.y),this.z=Math.min(this.z,t.z),this}max(t){return this.x=Math.max(this.x,t.x),this.y=Math.max(this.y,t.y),this.z=Math.max(this.z,t.z),this}clamp(t,e){return this.x=Xt(this.x,t.x,e.x),this.y=Xt(this.y,t.y,e.y),this.z=Xt(this.z,t.z,e.z),this}clampScalar(t,e){return this.x=Xt(this.x,t,e),this.y=Xt(this.y,t,e),this.z=Xt(this.z,t,e),this}clampLength(t,e){let i=this.length();return this.divideScalar(i||1).multiplyScalar(Xt(i,t,e))}floor(){return this.x=Math.floor(this.x),this.y=Math.floor(this.y),this.z=Math.floor(this.z),this}ceil(){return this.x=Math.ceil(this.x),this.y=Math.ceil(this.y),this.z=Math.ceil(this.z),this}round(){return this.x=Math.round(this.x),this.y=Math.round(this.y),this.z=Math.round(this.z),this}roundToZero(){return this.x=Math.trunc(this.x),this.y=Math.trunc(this.y),this.z=Math.trunc(this.z),this}negate(){return this.x=-this.x,this.y=-this.y,this.z=-this.z,this}dot(t){return this.x*t.x+this.y*t.y+this.z*t.z}lengthSq(){return this.x*this.x+this.y*this.y+this.z*this.z}length(){return Math.sqrt(this.x*this.x+this.y*this.y+this.z*this.z)}manhattanLength(){return Math.abs(this.x)+Math.abs(this.y)+Math.abs(this.z)}normalize(){return this.divideScalar(this.length()||1)}setLength(t){return this.normalize().multiplyScalar(t)}lerp(t,e){return this.x+=(t.x-this.x)*e,this.y+=(t.y-this.y)*e,this.z+=(t.z-this.z)*e,this}lerpVectors(t,e,i){return this.x=t.x+(e.x-t.x)*i,this.y=t.y+(e.y-t.y)*i,this.z=t.z+(e.z-t.z)*i,this}cross(t){return this.crossVectors(this,t)}crossVectors(t,e){let{x:i,y:n,z:s}=t,{x:r,y:a,z:o}=e;return this.x=n*o-s*a,this.y=s*r-i*o,this.z=i*a-n*r,this}projectOnVector(t){let e=t.lengthSq();if(e===0)return this.set(0,0,0);let i=t.dot(this)/e;return this.copy(t).multiplyScalar(i)}projectOnPlane(t){return ba.copy(this).projectOnVector(t),this.sub(ba)}reflect(t){return this.sub(ba.copy(t).multiplyScalar(2*this.dot(t)))}angleTo(t){let e=Math.sqrt(this.lengthSq()*t.lengthSq());if(e===0)return Math.PI/2;let i=this.dot(t)/e;return Math.acos(Xt(i,-1,1))}distanceTo(t){return Math.sqrt(this.distanceToSquared(t))}distanceToSquared(t){let e=this.x-t.x,i=this.y-t.y,n=this.z-t.z;return e*e+i*i+n*n}manhattanDistanceTo(t){return Math.abs(this.x-t.x)+Math.abs(this.y-t.y)+Math.abs(this.z-t.z)}setFromSpherical(t){return this.setFromSphericalCoords(t.radius,t.phi,t.theta)}setFromSphericalCoords(t,e,i){let n=Math.sin(e)*t;return this.x=n*Math.sin(i),this.y=Math.cos(e)*t,this.z=n*Math.cos(i),this}setFromCylindrical(t){return this.setFromCylindricalCoords(t.radius,t.theta,t.y)}setFromCylindricalCoords(t,e,i){return this.x=t*Math.sin(e),this.y=i,this.z=t*Math.cos(e),this}setFromMatrixPosition(t){let e=t.elements;return this.x=e[12],this.y=e[13],this.z=e[14],this}setFromMatrixScale(t){let e=this.setFromMatrixColumn(t,0).length(),i=this.setFromMatrixColumn(t,1).length(),n=this.setFromMatrixColumn(t,2).length();return this.x=e,this.y=i,this.z=n,this}setFromMatrixColumn(t,e){return this.fromArray(t.elements,e*4)}setFromMatrix3Column(t,e){return this.fromArray(t.elements,e*3)}setFromEuler(t){return this.x=t._x,this.y=t._y,this.z=t._z,this}setFromColor(t){return this.x=t.r,this.y=t.g,this.z=t.b,this}equals(t){return t.x===this.x&&t.y===this.y&&t.z===this.z}fromArray(t,e=0){return this.x=t[e],this.y=t[e+1],this.z=t[e+2],this}toArray(t=[],e=0){return t[e]=this.x,t[e+1]=this.y,t[e+2]=this.z,t}fromBufferAttribute(t,e){return this.x=t.getX(e),this.y=t.getY(e),this.z=t.getZ(e),this}random(){return this.x=Math.random(),this.y=Math.random(),this.z=Math.random(),this}randomDirection(){let t=Math.random()*Math.PI*2,e=Math.random()*2-1,i=Math.sqrt(1-e*e);return this.x=i*Math.cos(t),this.y=e,this.z=i*Math.sin(t),this}*[Symbol.iterator](){yield this.x,yield this.y,yield this.z}}var ba=new w,Zh=new ae;class Ot{static{Ot.prototype.isMatrix3=!0}constructor(t,e,i,n,s,r,a,o,l){if(this.elements=[1,0,0,0,1,0,0,0,1],t!==void 0)this.set(t,e,i,n,s,r,a,o,l)}set(t,e,i,n,s,r,a,o,l){let h=this.elements;return h[0]=t,h[1]=n,h[2]=a,h[3]=e,h[4]=s,h[5]=o,h[6]=i,h[7]=r,h[8]=l,this}identity(){return this.set(1,0,0,0,1,0,0,0,1),this}copy(t){let e=this.elements,i=t.elements;return e[0]=i[0],e[1]=i[1],e[2]=i[2],e[3]=i[3],e[4]=i[4],e[5]=i[5],e[6]=i[6],e[7]=i[7],e[8]=i[8],this}extractBasis(t,e,i){return t.setFromMatrix3Column(this,0),e.setFromMatrix3Column(this,1),i.setFromMatrix3Column(this,2),this}setFromMatrix4(t){let e=t.elements;return this.set(e[0],e[4],e[8],e[1],e[5],e[9],e[2],e[6],e[10]),this}multiply(t){return this.multiplyMatrices(this,t)}premultiply(t){return this.multiplyMatrices(t,this)}multiplyMatrices(t,e){let i=t.elements,n=e.elements,s=this.elements,r=i[0],a=i[3],o=i[6],l=i[1],h=i[4],u=i[7],d=i[2],c=i[5],p=i[8],y=n[0],M=n[3],m=n[6],f=n[1],R=n[4],A=n[7],b=n[2],E=n[5],T=n[8];return s[0]=r*y+a*f+o*b,s[3]=r*M+a*R+o*E,s[6]=r*m+a*A+o*T,s[1]=l*y+h*f+u*b,s[4]=l*M+h*R+u*E,s[7]=l*m+h*A+u*T,s[2]=d*y+c*f+p*b,s[5]=d*M+c*R+p*E,s[8]=d*m+c*A+p*T,this}multiplyScalar(t){let e=this.elements;return e[0]*=t,e[3]*=t,e[6]*=t,e[1]*=t,e[4]*=t,e[7]*=t,e[2]*=t,e[5]*=t,e[8]*=t,this}determinant(){let t=this.elements,e=t[0],i=t[1],n=t[2],s=t[3],r=t[4],a=t[5],o=t[6],l=t[7],h=t[8];return e*r*h-e*a*l-i*s*h+i*a*o+n*s*l-n*r*o}invert(){let t=this.elements,e=t[0],i=t[1],n=t[2],s=t[3],r=t[4],a=t[5],o=t[6],l=t[7],h=t[8],u=h*r-a*l,d=a*o-h*s,c=l*s-r*o,p=e*u+i*d+n*c;if(p===0)return this.set(0,0,0,0,0,0,0,0,0);let y=1/p;return t[0]=u*y,t[1]=(n*l-h*i)*y,t[2]=(a*i-n*r)*y,t[3]=d*y,t[4]=(h*e-n*o)*y,t[5]=(n*s-a*e)*y,t[6]=c*y,t[7]=(i*o-l*e)*y,t[8]=(r*e-i*s)*y,this}transpose(){let t,e=this.elements;return t=e[1],e[1]=e[3],e[3]=t,t=e[2],e[2]=e[6],e[6]=t,t=e[5],e[5]=e[7],e[7]=t,this}getNormalMatrix(t){return this.setFromMatrix4(t).invert().transpose()}transposeIntoArray(t){let e=this.elements;return t[0]=e[0],t[1]=e[3],t[2]=e[6],t[3]=e[1],t[4]=e[4],t[5]=e[7],t[6]=e[2],t[7]=e[5],t[8]=e[8],this}setUvTransform(t,e,i,n,s,r,a){let o=Math.cos(s),l=Math.sin(s);return this.set(i*o,i*l,-i*(o*r+l*a)+r+t,-n*l,n*o,-n*(-l*r+o*a)+a+e,0,0,1),this}scale(t,e){return yn("Matrix3: .scale() is deprecated. Use .makeScale() instead."),this.premultiply(Sa.makeScale(t,e)),this}rotate(t){return yn("Matrix3: .rotate() is deprecated. Use .makeRotation() instead."),this.premultiply(Sa.makeRotation(-t)),this}translate(t,e){return yn("Matrix3: .translate() is deprecated. Use .makeTranslation() instead."),this.premultiply(Sa.makeTranslation(t,e)),this}makeTranslation(t,e){if(t.isVector2)this.set(1,0,t.x,0,1,t.y,0,0,1);else this.set(1,0,t,0,1,e,0,0,1);return this}makeRotation(t){let e=Math.cos(t),i=Math.sin(t);return this.set(e,-i,0,i,e,0,0,0,1),this}makeScale(t,e){return this.set(t,0,0,0,e,0,0,0,1),this}equals(t){let e=this.elements,i=t.elements;for(let n=0;n<9;n++)if(e[n]!==i[n])return!1;return!0}fromArray(t,e=0){for(let i=0;i<9;i++)this.elements[i]=t[i+e];return this}toArray(t=[],e=0){let i=this.elements;return t[e]=i[0],t[e+1]=i[1],t[e+2]=i[2],t[e+3]=i[3],t[e+4]=i[4],t[e+5]=i[5],t[e+6]=i[6],t[e+7]=i[7],t[e+8]=i[8],t}clone(){return new this.constructor().fromArray(this.elements)}}var Sa=new Ot,$h=new Ot().set(0.4123908,0.3575843,0.1804808,0.212639,0.7151687,0.0721923,0.0193308,0.1191948,0.9505322),Jh=new Ot().set(3.2409699,-1.5373832,-0.4986108,-0.9692436,1.8759675,0.0415551,0.0556301,-0.203977,1.0569715);function Vf(){let t={enabled:!0,workingColorSpace:"srgb-linear",spaces:{},convert:function(s,r,a){if(this.enabled===!1||r===a||!r||!a)return s;if(this.spaces[r].transfer==="srgb")s.r=ki(s.r),s.g=ki(s.g),s.b=ki(s.b);if(this.spaces[r].primaries!==this.spaces[a].primaries)s.applyMatrix3(this.spaces[r].toXYZ),s.applyMatrix3(this.spaces[a].fromXYZ);if(this.spaces[a].transfer==="srgb")s.r=Zn(s.r),s.g=Zn(s.g),s.b=Zn(s.b);return s},workingToColorSpace:function(s,r){return this.convert(s,this.workingColorSpace,r)},colorSpaceToWorking:function(s,r){return this.convert(s,r,this.workingColorSpace)},getPrimaries:function(s){return this.spaces[s].primaries},getTransfer:function(s){if(s==="")return"linear";return this.spaces[s].transfer},getToneMappingMode:function(s){return this.spaces[s].outputColorSpaceConfig.toneMappingMode||"standard"},getLuminanceCoefficients:function(s,r=this.workingColorSpace){return s.fromArray(this.spaces[r].luminanceCoefficients)},define:function(s){Object.assign(this.spaces,s)},_getMatrix:function(s,r,a){return s.copy(this.spaces[r].toXYZ).multiply(this.spaces[a].fromXYZ)},_getDrawingBufferColorSpace:function(s){return this.spaces[s].outputColorSpaceConfig.drawingBufferColorSpace},_getUnpackColorSpace:function(s=this.workingColorSpace){return this.spaces[s].workingColorSpaceConfig.unpackColorSpace},fromWorkingColorSpace:function(s,r){return yn("ColorManagement: .fromWorkingColorSpace() has been renamed to .workingToColorSpace()."),t.workingToColorSpace(s,r)},toWorkingColorSpace:function(s,r){return yn("ColorManagement: .toWorkingColorSpace() has been renamed to .colorSpaceToWorking()."),t.colorSpaceToWorking(s,r)}},e=[0.64,0.33,0.3,0.6,0.15,0.06],i=[0.2126,0.7152,0.0722],n=[0.3127,0.329];return t.define({["srgb-linear"]:{primaries:e,whitePoint:n,transfer:"linear",toXYZ:$h,fromXYZ:Jh,luminanceCoefficients:i,workingColorSpaceConfig:{unpackColorSpace:"srgb"},outputColorSpaceConfig:{drawingBufferColorSpace:"srgb"}},["srgb"]:{primaries:e,whitePoint:n,transfer:"srgb",toXYZ:$h,fromXYZ:Jh,luminanceCoefficients:i,outputColorSpaceConfig:{drawingBufferColorSpace:"srgb"}}}),t}var $t=Vf();function ki(t){return t<0.04045?t*0.0773993808:Math.pow(t*0.9478672986+0.0521327014,2.4)}function Zn(t){return t<0.0031308?t*12.92:1.055*Math.pow(t,0.41666)-0.055}var Fn;class Zo{static getDataURL(t,e="image/png"){if(/^data:/i.test(t.src))return t.src;if(typeof HTMLCanvasElement>"u")return t.src;let i;if(t instanceof HTMLCanvasElement)i=t;else{if(Fn===void 0)Fn=Ss("canvas");Fn.width=t.width,Fn.height=t.height;let n=Fn.getContext("2d");if(t instanceof ImageData)n.putImageData(t,0,0);else n.drawImage(t,0,0,t.width,t.height);i=Fn}return i.toDataURL(e)}static sRGBToLinear(t){if(typeof HTMLImageElement<"u"&&t instanceof HTMLImageElement||typeof HTMLCanvasElement<"u"&&t instanceof HTMLCanvasElement||typeof ImageBitmap<"u"&&t instanceof ImageBitmap){let e=Ss("canvas");e.width=t.width,e.height=t.height;let i=e.getContext("2d");i.drawImage(t,0,0,t.width,t.height);let n=i.getImageData(0,0,t.width,t.height),s=n.data;for(let r=0;r<s.length;r++)s[r]=ki(s[r]/255)*255;return i.putImageData(n,0,0),e}else if(t.data){let e=t.data.slice(0);for(let i=0;i<e.length;i++)if(e instanceof Uint8Array||e instanceof Uint8ClampedArray)e[i]=Math.floor(ki(e[i]/255)*255);else e[i]=ki(e[i]);return{data:e,width:t.width,height:t.height}}else return Pt("ImageUtils.sRGBToLinear(): Unsupported image type. No color space conversion applied."),t}}var Wf=0;class Rs{constructor(t=null){this.isSource=!0,Object.defineProperty(this,"id",{value:Wf++}),this.uuid=es(),this.data=t,this.dataReady=!0,this.version=0}getSize(t){let e=this.data;if(typeof HTMLVideoElement<"u"&&e instanceof HTMLVideoElement)t.set(e.videoWidth,e.videoHeight,0);else if(typeof VideoFrame<"u"&&e instanceof VideoFrame)t.set(e.displayWidth,e.displayHeight,0);else if(e!==null)t.set(e.width,e.height,e.depth||0);else t.set(0,0,0);return t}set needsUpdate(t){if(t===!0)this.version++}toJSON(t){let e=t===void 0||typeof t==="string";if(!e&&t.images[this.uuid]!==void 0)return t.images[this.uuid];let i={uuid:this.uuid,url:""},n=this.data;if(n!==null){let s;if(Array.isArray(n)){s=[];for(let r=0,a=n.length;r<a;r++)if(n[r].isDataTexture)s.push(Ma(n[r].image));else s.push(Ma(n[r]))}else s=Ma(n);i.url=s}if(!e)t.images[this.uuid]=i;return i}}function Ma(t){if(typeof HTMLImageElement<"u"&&t instanceof HTMLImageElement||typeof HTMLCanvasElement<"u"&&t instanceof HTMLCanvasElement||typeof ImageBitmap<"u"&&t instanceof ImageBitmap)return Zo.getDataURL(t);else if(t.data)return{data:Array.from(t.data),width:t.width,height:t.height,type:t.data.constructor.name};else return Pt("Texture: Unable to serialize Texture."),{}}var Xf=0,wa=new w;class We extends Vi{constructor(t=We.DEFAULT_IMAGE,e=We.DEFAULT_MAPPING,i=1001,n=1001,s=1006,r=1008,a=1023,o=1009,l=We.DEFAULT_ANISOTROPY,h=""){super();this.isTexture=!0,Object.defineProperty(this,"id",{value:Xf++}),this.uuid=es(),this.name="",this.source=new Rs(t),this.mipmaps=[],this.mapping=e,this.channel=0,this.wrapS=i,this.wrapT=n,this.magFilter=s,this.minFilter=r,this.anisotropy=l,this.format=a,this.internalFormat=null,this.type=o,this.offset=new Ft(0,0),this.repeat=new Ft(1,1),this.center=new Ft(0,0),this.rotation=0,this.matrixAutoUpdate=!0,this.matrix=new Ot,this.generateMipmaps=!0,this.premultiplyAlpha=!1,this.flipY=!0,this.unpackAlignment=4,this.colorSpace=h,this.userData={},this.updateRanges=[],this.version=0,this.onUpdate=null,this.renderTarget=null,this.isRenderTargetTexture=!1,this.isArrayTexture=t&&t.depth&&t.depth>1?!0:!1,this.pmremVersion=0,this.normalized=!1}get width(){return this.source.getSize(wa).x}get height(){return this.source.getSize(wa).y}get depth(){return this.source.getSize(wa).z}get image(){return this.source.data}set image(t){this.source.data=t}updateMatrix(){this.matrix.setUvTransform(this.offset.x,this.offset.y,this.repeat.x,this.repeat.y,this.rotation,this.center.x,this.center.y)}addUpdateRange(t,e){this.updateRanges.push({start:t,count:e})}clearUpdateRanges(){this.updateRanges.length=0}clone(){return new this.constructor().copy(this)}copy(t){return this.name=t.name,this.source=t.source,this.mipmaps=t.mipmaps.slice(0),this.mapping=t.mapping,this.channel=t.channel,this.wrapS=t.wrapS,this.wrapT=t.wrapT,this.magFilter=t.magFilter,this.minFilter=t.minFilter,this.anisotropy=t.anisotropy,this.format=t.format,this.internalFormat=t.internalFormat,this.type=t.type,this.normalized=t.normalized,this.offset.copy(t.offset),this.repeat.copy(t.repeat),this.center.copy(t.center),this.rotation=t.rotation,this.matrixAutoUpdate=t.matrixAutoUpdate,this.matrix.copy(t.matrix),this.generateMipmaps=t.generateMipmaps,this.premultiplyAlpha=t.premultiplyAlpha,this.flipY=t.flipY,this.unpackAlignment=t.unpackAlignment,this.colorSpace=t.colorSpace,this.renderTarget=t.renderTarget,this.isRenderTargetTexture=t.isRenderTargetTexture,this.isArrayTexture=t.isArrayTexture,this.userData=JSON.parse(JSON.stringify(t.userData)),this.needsUpdate=!0,this}setValues(t){for(let e in t){let i=t[e];if(i===void 0){Pt(`Texture.setValues(): parameter '${e}' has value of undefined.`);continue}let n=this[e];if(n===void 0){Pt(`Texture.setValues(): property '${e}' does not exist.`);continue}if(n&&i&&(n.isVector2&&i.isVector2))n.copy(i);else if(n&&i&&(n.isVector3&&i.isVector3))n.copy(i);else if(n&&i&&(n.isMatrix3&&i.isMatrix3))n.copy(i);else this[e]=i}}toJSON(t){let e=t===void 0||typeof t==="string";if(!e&&t.textures[this.uuid]!==void 0)return t.textures[this.uuid];let i={metadata:{version:4.7,type:"Texture",generator:"Texture.toJSON"},uuid:this.uuid,name:this.name,image:this.source.toJSON(t).uuid,mapping:this.mapping,channel:this.channel,repeat:[this.repeat.x,this.repeat.y],offset:[this.offset.x,this.offset.y],center:[this.center.x,this.center.y],rotation:this.rotation,wrap:[this.wrapS,this.wrapT],format:this.format,internalFormat:this.internalFormat,type:this.type,normalized:this.normalized,colorSpace:this.colorSpace,minFilter:this.minFilter,magFilter:this.magFilter,anisotropy:this.anisotropy,flipY:this.flipY,generateMipmaps:this.generateMipmaps,premultiplyAlpha:this.premultiplyAlpha,unpackAlignment:this.unpackAlignment};if(Object.keys(this.userData).length>0)i.userData=this.userData;if(!e)t.textures[this.uuid]=i;return i}dispose(){this.dispatchEvent({type:"dispose"})}transformUv(t){if(this.mapping!==300)return t;if(t.applyMatrix3(this.matrix),t.x<0||t.x>1)switch(this.wrapS){case 1000:t.x=t.x-Math.floor(t.x);break;case 1001:t.x=t.x<0?0:1;break;case 1002:if(Math.abs(Math.floor(t.x)%2)===1)t.x=Math.ceil(t.x)-t.x;else t.x=t.x-Math.floor(t.x);break}if(t.y<0||t.y>1)switch(this.wrapT){case 1000:t.y=t.y-Math.floor(t.y);break;case 1001:t.y=t.y<0?0:1;break;case 1002:if(Math.abs(Math.floor(t.y)%2)===1)t.y=Math.ceil(t.y)-t.y;else t.y=t.y-Math.floor(t.y);break}if(this.flipY)t.y=1-t.y;return t}set needsUpdate(t){if(t===!0)this.version++,this.source.needsUpdate=!0}set needsPMREMUpdate(t){if(t===!0)this.pmremVersion++}}We.DEFAULT_IMAGE=null;We.DEFAULT_MAPPING=300;We.DEFAULT_ANISOTROPY=1;class ee{static{ee.prototype.isVector4=!0}constructor(t=0,e=0,i=0,n=1){this.x=t,this.y=e,this.z=i,this.w=n}get width(){return this.z}set width(t){this.z=t}get height(){return this.w}set height(t){this.w=t}set(t,e,i,n){return this.x=t,this.y=e,this.z=i,this.w=n,this}setScalar(t){return this.x=t,this.y=t,this.z=t,this.w=t,this}setX(t){return this.x=t,this}setY(t){return this.y=t,this}setZ(t){return this.z=t,this}setW(t){return this.w=t,this}setComponent(t,e){switch(t){case 0:this.x=e;break;case 1:this.y=e;break;case 2:this.z=e;break;case 3:this.w=e;break;default:throw Error("THREE.Vector4: index is out of range: "+t)}return this}getComponent(t){switch(t){case 0:return this.x;case 1:return this.y;case 2:return this.z;case 3:return this.w;default:throw Error("THREE.Vector4: index is out of range: "+t)}}clone(){return new this.constructor(this.x,this.y,this.z,this.w)}copy(t){return this.x=t.x,this.y=t.y,this.z=t.z,this.w=t.w!==void 0?t.w:1,this}add(t){return this.x+=t.x,this.y+=t.y,this.z+=t.z,this.w+=t.w,this}addScalar(t){return this.x+=t,this.y+=t,this.z+=t,this.w+=t,this}addVectors(t,e){return this.x=t.x+e.x,this.y=t.y+e.y,this.z=t.z+e.z,this.w=t.w+e.w,this}addScaledVector(t,e){return this.x+=t.x*e,this.y+=t.y*e,this.z+=t.z*e,this.w+=t.w*e,this}sub(t){return this.x-=t.x,this.y-=t.y,this.z-=t.z,this.w-=t.w,this}subScalar(t){return this.x-=t,this.y-=t,this.z-=t,this.w-=t,this}subVectors(t,e){return this.x=t.x-e.x,this.y=t.y-e.y,this.z=t.z-e.z,this.w=t.w-e.w,this}multiply(t){return this.x*=t.x,this.y*=t.y,this.z*=t.z,this.w*=t.w,this}multiplyScalar(t){return this.x*=t,this.y*=t,this.z*=t,this.w*=t,this}applyMatrix4(t){let e=this.x,i=this.y,n=this.z,s=this.w,r=t.elements;return this.x=r[0]*e+r[4]*i+r[8]*n+r[12]*s,this.y=r[1]*e+r[5]*i+r[9]*n+r[13]*s,this.z=r[2]*e+r[6]*i+r[10]*n+r[14]*s,this.w=r[3]*e+r[7]*i+r[11]*n+r[15]*s,this}divide(t){return this.x/=t.x,this.y/=t.y,this.z/=t.z,this.w/=t.w,this}divideScalar(t){return this.multiplyScalar(1/t)}setAxisAngleFromQuaternion(t){this.w=2*Math.acos(t.w);let e=Math.sqrt(1-t.w*t.w);if(e<0.0001)this.x=1,this.y=0,this.z=0;else this.x=t.x/e,this.y=t.y/e,this.z=t.z/e;return this}setAxisAngleFromRotationMatrix(t){let e,i,n,s,r=0.01,a=0.1,o=t.elements,l=o[0],h=o[4],u=o[8],d=o[1],c=o[5],p=o[9],y=o[2],M=o[6],m=o[10];if(Math.abs(h-d)<0.01&&Math.abs(u-y)<0.01&&Math.abs(p-M)<0.01){if(Math.abs(h+d)<0.1&&Math.abs(u+y)<0.1&&Math.abs(p+M)<0.1&&Math.abs(l+c+m-3)<0.1)return this.set(1,0,0,0),this;e=Math.PI;let R=(l+1)/2,A=(c+1)/2,b=(m+1)/2,E=(h+d)/4,T=(u+y)/4,P=(p+M)/4;if(R>A&&R>b)if(R<0.01)i=0,n=0.707106781,s=0.707106781;else i=Math.sqrt(R),n=E/i,s=T/i;else if(A>b)if(A<0.01)i=0.707106781,n=0,s=0.707106781;else n=Math.sqrt(A),i=E/n,s=P/n;else if(b<0.01)i=0.707106781,n=0.707106781,s=0;else s=Math.sqrt(b),i=T/s,n=P/s;return this.set(i,n,s,e),this}let f=Math.sqrt((M-p)*(M-p)+(u-y)*(u-y)+(d-h)*(d-h));if(Math.abs(f)<0.001)f=1;return this.x=(M-p)/f,this.y=(u-y)/f,this.z=(d-h)/f,this.w=Math.acos((l+c+m-1)/2),this}setFromMatrixPosition(t){let e=t.elements;return this.x=e[12],this.y=e[13],this.z=e[14],this.w=e[15],this}min(t){return this.x=Math.min(this.x,t.x),this.y=Math.min(this.y,t.y),this.z=Math.min(this.z,t.z),this.w=Math.min(this.w,t.w),this}max(t){return this.x=Math.max(this.x,t.x),this.y=Math.max(this.y,t.y),this.z=Math.max(this.z,t.z),this.w=Math.max(this.w,t.w),this}clamp(t,e){return this.x=Xt(this.x,t.x,e.x),this.y=Xt(this.y,t.y,e.y),this.z=Xt(this.z,t.z,e.z),this.w=Xt(this.w,t.w,e.w),this}clampScalar(t,e){return this.x=Xt(this.x,t,e),this.y=Xt(this.y,t,e),this.z=Xt(this.z,t,e),this.w=Xt(this.w,t,e),this}clampLength(t,e){let i=this.length();return this.divideScalar(i||1).multiplyScalar(Xt(i,t,e))}floor(){return this.x=Math.floor(this.x),this.y=Math.floor(this.y),this.z=Math.floor(this.z),this.w=Math.floor(this.w),this}ceil(){return this.x=Math.ceil(this.x),this.y=Math.ceil(this.y),this.z=Math.ceil(this.z),this.w=Math.ceil(this.w),this}round(){return this.x=Math.round(this.x),this.y=Math.round(this.y),this.z=Math.round(this.z),this.w=Math.round(this.w),this}roundToZero(){return this.x=Math.trunc(this.x),this.y=Math.trunc(this.y),this.z=Math.trunc(this.z),this.w=Math.trunc(this.w),this}negate(){return this.x=-this.x,this.y=-this.y,this.z=-this.z,this.w=-this.w,this}dot(t){return this.x*t.x+this.y*t.y+this.z*t.z+this.w*t.w}lengthSq(){return this.x*this.x+this.y*this.y+this.z*this.z+this.w*this.w}length(){return Math.sqrt(this.x*this.x+this.y*this.y+this.z*this.z+this.w*this.w)}manhattanLength(){return Math.abs(this.x)+Math.abs(this.y)+Math.abs(this.z)+Math.abs(this.w)}normalize(){return this.divideScalar(this.length()||1)}setLength(t){return this.normalize().multiplyScalar(t)}lerp(t,e){return this.x+=(t.x-this.x)*e,this.y+=(t.y-this.y)*e,this.z+=(t.z-this.z)*e,this.w+=(t.w-this.w)*e,this}lerpVectors(t,e,i){return this.x=t.x+(e.x-t.x)*i,this.y=t.y+(e.y-t.y)*i,this.z=t.z+(e.z-t.z)*i,this.w=t.w+(e.w-t.w)*i,this}equals(t){return t.x===this.x&&t.y===this.y&&t.z===this.z&&t.w===this.w}fromArray(t,e=0){return this.x=t[e],this.y=t[e+1],this.z=t[e+2],this.w=t[e+3],this}toArray(t=[],e=0){return t[e]=this.x,t[e+1]=this.y,t[e+2]=this.z,t[e+3]=this.w,t}fromBufferAttribute(t,e){return this.x=t.getX(e),this.y=t.getY(e),this.z=t.getZ(e),this.w=t.getW(e),this}random(){return this.x=Math.random(),this.y=Math.random(),this.z=Math.random(),this.w=Math.random(),this}*[Symbol.iterator](){yield this.x,yield this.y,yield this.z,yield this.w}}class $o extends Vi{constructor(t=1,e=1,i={}){super();i=Object.assign({generateMipmaps:!1,internalFormat:null,minFilter:1006,depthBuffer:!0,stencilBuffer:!1,resolveDepthBuffer:!0,resolveStencilBuffer:!0,depthTexture:null,samples:0,count:1,depth:1,multiview:!1,useArrayDepthTexture:!1},i),this.isRenderTarget=!0,this.width=t,this.height=e,this.depth=i.depth,this.scissor=new ee(0,0,t,e),this.scissorTest=!1,this.viewport=new ee(0,0,t,e),this.textures=[];let n={width:t,height:e,depth:i.depth},s=new We(n),r=i.count;for(let a=0;a<r;a++)this.textures[a]=s.clone(),this.textures[a].isRenderTargetTexture=!0,this.textures[a].renderTarget=this;this._setTextureOptions(i),this.depthBuffer=i.depthBuffer,this.stencilBuffer=i.stencilBuffer,this.resolveDepthBuffer=i.resolveDepthBuffer,this.resolveStencilBuffer=i.resolveStencilBuffer,this._depthTexture=null,this.depthTexture=i.depthTexture,this.samples=i.samples,this.multiview=i.multiview,this.useArrayDepthTexture=i.useArrayDepthTexture}_setTextureOptions(t={}){let e={minFilter:1006,generateMipmaps:!1,flipY:!1,internalFormat:null};if(t.mapping!==void 0)e.mapping=t.mapping;if(t.wrapS!==void 0)e.wrapS=t.wrapS;if(t.wrapT!==void 0)e.wrapT=t.wrapT;if(t.wrapR!==void 0)e.wrapR=t.wrapR;if(t.magFilter!==void 0)e.magFilter=t.magFilter;if(t.minFilter!==void 0)e.minFilter=t.minFilter;if(t.format!==void 0)e.format=t.format;if(t.type!==void 0)e.type=t.type;if(t.anisotropy!==void 0)e.anisotropy=t.anisotropy;if(t.colorSpace!==void 0)e.colorSpace=t.colorSpace;if(t.flipY!==void 0)e.flipY=t.flipY;if(t.generateMipmaps!==void 0)e.generateMipmaps=t.generateMipmaps;if(t.internalFormat!==void 0)e.internalFormat=t.internalFormat;for(let i=0;i<this.textures.length;i++)this.textures[i].setValues(e)}get texture(){return this.textures[0]}set texture(t){this.textures[0]=t}set depthTexture(t){if(this._depthTexture!==null)this._depthTexture.renderTarget=null;if(t!==null)t.renderTarget=this;this._depthTexture=t}get depthTexture(){return this._depthTexture}setSize(t,e,i=1){if(this.width!==t||this.height!==e||this.depth!==i){this.width=t,this.height=e,this.depth=i;for(let n=0,s=this.textures.length;n<s;n++)if(this.textures[n].image.width=t,this.textures[n].image.height=e,this.textures[n].image.depth=i,this.textures[n].isData3DTexture!==!0)this.textures[n].isArrayTexture=this.textures[n].image.depth>1;this.dispose()}this.viewport.set(0,0,t,e),this.scissor.set(0,0,t,e)}clone(){return new this.constructor().copy(this)}copy(t){this.width=t.width,this.height=t.height,this.depth=t.depth,this.scissor.copy(t.scissor),this.scissorTest=t.scissorTest,this.viewport.copy(t.viewport),this.textures.length=0;for(let e=0,i=t.textures.length;e<i;e++){this.textures[e]=t.textures[e].clone(),this.textures[e].isRenderTargetTexture=!0,this.textures[e].renderTarget=this;let n=Object.assign({},t.textures[e].image);this.textures[e].source=new Rs(n)}if(this.depthBuffer=t.depthBuffer,this.stencilBuffer=t.stencilBuffer,this.resolveDepthBuffer=t.resolveDepthBuffer,this.resolveStencilBuffer=t.resolveStencilBuffer,t.depthTexture!==null)this.depthTexture=t.depthTexture.clone();return this.samples=t.samples,this.multiview=t.multiview,this.useArrayDepthTexture=t.useArrayDepthTexture,this}dispose(){this.dispatchEvent({type:"dispose"})}}class pi extends $o{constructor(t=1,e=1,i={}){super(t,e,i);this.isWebGLRenderTarget=!0}}class Pr extends We{constructor(t=null,e=1,i=1,n=1){super(null);this.isDataArrayTexture=!0,this.image={data:t,width:e,height:i,depth:n},this.magFilter=1003,this.minFilter=1003,this.wrapR=1001,this.generateMipmaps=!1,this.flipY=!1,this.unpackAlignment=1,this.layerUpdates=new Set}addLayerUpdate(t){this.layerUpdates.add(t)}clearLayerUpdates(){this.layerUpdates.clear()}}class Jo extends We{constructor(t=null,e=1,i=1,n=1){super(null);this.isData3DTexture=!0,this.image={data:t,width:e,height:i,depth:n},this.magFilter=1003,this.minFilter=1003,this.wrapR=1001,this.generateMipmaps=!1,this.flipY=!1,this.unpackAlignment=1}}class Ut{static{Ut.prototype.isMatrix4=!0}constructor(t,e,i,n,s,r,a,o,l,h,u,d,c,p,y,M){if(this.elements=[1,0,0,0,0,1,0,0,0,0,1,0,0,0,0,1],t!==void 0)this.set(t,e,i,n,s,r,a,o,l,h,u,d,c,p,y,M)}set(t,e,i,n,s,r,a,o,l,h,u,d,c,p,y,M){let m=this.elements;return m[0]=t,m[4]=e,m[8]=i,m[12]=n,m[1]=s,m[5]=r,m[9]=a,m[13]=o,m[2]=l,m[6]=h,m[10]=u,m[14]=d,m[3]=c,m[7]=p,m[11]=y,m[15]=M,this}identity(){return this.set(1,0,0,0,0,1,0,0,0,0,1,0,0,0,0,1),this}clone(){return new Ut().fromArray(this.elements)}copy(t){let e=this.elements,i=t.elements;return e[0]=i[0],e[1]=i[1],e[2]=i[2],e[3]=i[3],e[4]=i[4],e[5]=i[5],e[6]=i[6],e[7]=i[7],e[8]=i[8],e[9]=i[9],e[10]=i[10],e[11]=i[11],e[12]=i[12],e[13]=i[13],e[14]=i[14],e[15]=i[15],this}copyPosition(t){let e=this.elements,i=t.elements;return e[12]=i[12],e[13]=i[13],e[14]=i[14],this}setFromMatrix3(t){let e=t.elements;return this.set(e[0],e[3],e[6],0,e[1],e[4],e[7],0,e[2],e[5],e[8],0,0,0,0,1),this}extractBasis(t,e,i){if(this.determinantAffine()===0)return t.set(1,0,0),e.set(0,1,0),i.set(0,0,1),this;return t.setFromMatrixColumn(this,0),e.setFromMatrixColumn(this,1),i.setFromMatrixColumn(this,2),this}makeBasis(t,e,i){return this.set(t.x,e.x,i.x,0,t.y,e.y,i.y,0,t.z,e.z,i.z,0,0,0,0,1),this}extractRotation(t){if(t.determinantAffine()===0)return this.identity();let e=this.elements,i=t.elements,n=1/On.setFromMatrixColumn(t,0).length(),s=1/On.setFromMatrixColumn(t,1).length(),r=1/On.setFromMatrixColumn(t,2).length();return e[0]=i[0]*n,e[1]=i[1]*n,e[2]=i[2]*n,e[3]=0,e[4]=i[4]*s,e[5]=i[5]*s,e[6]=i[6]*s,e[7]=0,e[8]=i[8]*r,e[9]=i[9]*r,e[10]=i[10]*r,e[11]=0,e[12]=0,e[13]=0,e[14]=0,e[15]=1,this}makeRotationFromEuler(t){let e=this.elements,{x:i,y:n,z:s}=t,r=Math.cos(i),a=Math.sin(i),o=Math.cos(n),l=Math.sin(n),h=Math.cos(s),u=Math.sin(s);if(t.order==="XYZ"){let d=r*h,c=r*u,p=a*h,y=a*u;e[0]=o*h,e[4]=-o*u,e[8]=l,e[1]=c+p*l,e[5]=d-y*l,e[9]=-a*o,e[2]=y-d*l,e[6]=p+c*l,e[10]=r*o}else if(t.order==="YXZ"){let d=o*h,c=o*u,p=l*h,y=l*u;e[0]=d+y*a,e[4]=p*a-c,e[8]=r*l,e[1]=r*u,e[5]=r*h,e[9]=-a,e[2]=c*a-p,e[6]=y+d*a,e[10]=r*o}else if(t.order==="ZXY"){let d=o*h,c=o*u,p=l*h,y=l*u;e[0]=d-y*a,e[4]=-r*u,e[8]=p+c*a,e[1]=c+p*a,e[5]=r*h,e[9]=y-d*a,e[2]=-r*l,e[6]=a,e[10]=r*o}else if(t.order==="ZYX"){let d=r*h,c=r*u,p=a*h,y=a*u;e[0]=o*h,e[4]=p*l-c,e[8]=d*l+y,e[1]=o*u,e[5]=y*l+d,e[9]=c*l-p,e[2]=-l,e[6]=a*o,e[10]=r*o}else if(t.order==="YZX"){let d=r*o,c=r*l,p=a*o,y=a*l;e[0]=o*h,e[4]=y-d*u,e[8]=p*u+c,e[1]=u,e[5]=r*h,e[9]=-a*h,e[2]=-l*h,e[6]=c*u+p,e[10]=d-y*u}else if(t.order==="XZY"){let d=r*o,c=r*l,p=a*o,y=a*l;e[0]=o*h,e[4]=-u,e[8]=l*h,e[1]=d*u+y,e[5]=r*h,e[9]=c*u-p,e[2]=p*u-c,e[6]=a*h,e[10]=y*u+d}return e[3]=0,e[7]=0,e[11]=0,e[12]=0,e[13]=0,e[14]=0,e[15]=1,this}makeRotationFromQuaternion(t){return this.compose(qf,t,Yf)}lookAt(t,e,i){let n=this.elements;if(ai.subVectors(t,e),ai.lengthSq()===0)ai.z=1;if(ai.normalize(),Ji.crossVectors(i,ai),Ji.lengthSq()===0){if(Math.abs(i.z)===1)ai.x+=0.0001;else ai.z+=0.0001;ai.normalize(),Ji.crossVectors(i,ai)}return Ji.normalize(),Js.crossVectors(ai,Ji),n[0]=Ji.x,n[4]=Js.x,n[8]=ai.x,n[1]=Ji.y,n[5]=Js.y,n[9]=ai.y,n[2]=Ji.z,n[6]=Js.z,n[10]=ai.z,this}multiply(t){return this.multiplyMatrices(this,t)}premultiply(t){return this.multiplyMatrices(t,this)}multiplyMatrices(t,e){let i=t.elements,n=e.elements,s=this.elements,r=i[0],a=i[4],o=i[8],l=i[12],h=i[1],u=i[5],d=i[9],c=i[13],p=i[2],y=i[6],M=i[10],m=i[14],f=i[3],R=i[7],A=i[11],b=i[15],E=n[0],T=n[4],P=n[8],x=n[12],S=n[1],V=n[5],C=n[9],G=n[13],J=n[2],k=n[6],q=n[10],W=n[14],O=n[3],Q=n[7],et=n[11],lt=n[15];return s[0]=r*E+a*S+o*J+l*O,s[4]=r*T+a*V+o*k+l*Q,s[8]=r*P+a*C+o*q+l*et,s[12]=r*x+a*G+o*W+l*lt,s[1]=h*E+u*S+d*J+c*O,s[5]=h*T+u*V+d*k+c*Q,s[9]=h*P+u*C+d*q+c*et,s[13]=h*x+u*G+d*W+c*lt,s[2]=p*E+y*S+M*J+m*O,s[6]=p*T+y*V+M*k+m*Q,s[10]=p*P+y*C+M*q+m*et,s[14]=p*x+y*G+M*W+m*lt,s[3]=f*E+R*S+A*J+b*O,s[7]=f*T+R*V+A*k+b*Q,s[11]=f*P+R*C+A*q+b*et,s[15]=f*x+R*G+A*W+b*lt,this}multiplyScalar(t){let e=this.elements;return e[0]*=t,e[4]*=t,e[8]*=t,e[12]*=t,e[1]*=t,e[5]*=t,e[9]*=t,e[13]*=t,e[2]*=t,e[6]*=t,e[10]*=t,e[14]*=t,e[3]*=t,e[7]*=t,e[11]*=t,e[15]*=t,this}determinant(){let t=this.elements,e=t[0],i=t[4],n=t[8],s=t[12],r=t[1],a=t[5],o=t[9],l=t[13],h=t[2],u=t[6],d=t[10],c=t[14],p=t[3],y=t[7],M=t[11],m=t[15],f=o*c-l*d,R=a*c-l*u,A=a*d-o*u,b=r*c-l*h,E=r*d-o*h,T=r*u-a*h;return e*(y*f-M*R+m*A)-i*(p*f-M*b+m*E)+n*(p*R-y*b+m*T)-s*(p*A-y*E+M*T)}determinantAffine(){let t=this.elements,e=t[0],i=t[4],n=t[8],s=t[1],r=t[5],a=t[9],o=t[2],l=t[6],h=t[10];return e*(r*h-a*l)-i*(s*h-a*o)+n*(s*l-r*o)}transpose(){let t=this.elements,e;return e=t[1],t[1]=t[4],t[4]=e,e=t[2],t[2]=t[8],t[8]=e,e=t[6],t[6]=t[9],t[9]=e,e=t[3],t[3]=t[12],t[12]=e,e=t[7],t[7]=t[13],t[13]=e,e=t[11],t[11]=t[14],t[14]=e,this}setPosition(t,e,i){let n=this.elements;if(t.isVector3)n[12]=t.x,n[13]=t.y,n[14]=t.z;else n[12]=t,n[13]=e,n[14]=i;return this}invert(){let t=this.elements,e=t[0],i=t[1],n=t[2],s=t[3],r=t[4],a=t[5],o=t[6],l=t[7],h=t[8],u=t[9],d=t[10],c=t[11],p=t[12],y=t[13],M=t[14],m=t[15],f=e*a-i*r,R=e*o-n*r,A=e*l-s*r,b=i*o-n*a,E=i*l-s*a,T=n*l-s*o,P=h*y-u*p,x=h*M-d*p,S=h*m-c*p,V=u*M-d*y,C=u*m-c*y,G=d*m-c*M,J=f*G-R*C+A*V+b*S-E*x+T*P;if(J===0)return this.set(0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0);let k=1/J;return t[0]=(a*G-o*C+l*V)*k,t[1]=(n*C-i*G-s*V)*k,t[2]=(y*T-M*E+m*b)*k,t[3]=(d*E-u*T-c*b)*k,t[4]=(o*S-r*G-l*x)*k,t[5]=(e*G-n*S+s*x)*k,t[6]=(M*A-p*T-m*R)*k,t[7]=(h*T-d*A+c*R)*k,t[8]=(r*C-a*S+l*P)*k,t[9]=(i*S-e*C-s*P)*k,t[10]=(p*E-y*A+m*f)*k,t[11]=(u*A-h*E-c*f)*k,t[12]=(a*x-r*V-o*P)*k,t[13]=(e*V-i*x+n*P)*k,t[14]=(y*R-p*b-M*f)*k,t[15]=(h*b-u*R+d*f)*k,this}scale(t){let e=this.elements,{x:i,y:n,z:s}=t;return e[0]*=i,e[4]*=n,e[8]*=s,e[1]*=i,e[5]*=n,e[9]*=s,e[2]*=i,e[6]*=n,e[10]*=s,e[3]*=i,e[7]*=n,e[11]*=s,this}getMaxScaleOnAxis(){let t=this.elements,e=t[0]*t[0]+t[1]*t[1]+t[2]*t[2],i=t[4]*t[4]+t[5]*t[5]+t[6]*t[6],n=t[8]*t[8]+t[9]*t[9]+t[10]*t[10];return Math.sqrt(Math.max(e,i,n))}makeTranslation(t,e,i){if(t.isVector3)this.set(1,0,0,t.x,0,1,0,t.y,0,0,1,t.z,0,0,0,1);else this.set(1,0,0,t,0,1,0,e,0,0,1,i,0,0,0,1);return this}makeRotationX(t){let e=Math.cos(t),i=Math.sin(t);return this.set(1,0,0,0,0,e,-i,0,0,i,e,0,0,0,0,1),this}makeRotationY(t){let e=Math.cos(t),i=Math.sin(t);return this.set(e,0,i,0,0,1,0,0,-i,0,e,0,0,0,0,1),this}makeRotationZ(t){let e=Math.cos(t),i=Math.sin(t);return this.set(e,-i,0,0,i,e,0,0,0,0,1,0,0,0,0,1),this}makeRotationAxis(t,e){let i=Math.cos(e),n=Math.sin(e),s=1-i,{x:r,y:a,z:o}=t,l=s*r,h=s*a;return this.set(l*r+i,l*a-n*o,l*o+n*a,0,l*a+n*o,h*a+i,h*o-n*r,0,l*o-n*a,h*o+n*r,s*o*o+i,0,0,0,0,1),this}makeScale(t,e,i){return this.set(t,0,0,0,0,e,0,0,0,0,i,0,0,0,0,1),this}makeShear(t,e,i,n,s,r){return this.set(1,i,s,0,t,1,r,0,e,n,1,0,0,0,0,1),this}compose(t,e,i){let n=this.elements,{_x:s,_y:r,_z:a,_w:o}=e,l=s+s,h=r+r,u=a+a,d=s*l,c=s*h,p=s*u,y=r*h,M=r*u,m=a*u,f=o*l,R=o*h,A=o*u,{x:b,y:E,z:T}=i;return n[0]=(1-(y+m))*b,n[1]=(c+A)*b,n[2]=(p-R)*b,n[3]=0,n[4]=(c-A)*E,n[5]=(1-(d+m))*E,n[6]=(M+f)*E,n[7]=0,n[8]=(p+R)*T,n[9]=(M-f)*T,n[10]=(1-(d+y))*T,n[11]=0,n[12]=t.x,n[13]=t.y,n[14]=t.z,n[15]=1,this}decompose(t,e,i){let n=this.elements;t.x=n[12],t.y=n[13],t.z=n[14];let s=this.determinantAffine();if(s===0)return i.set(1,1,1),e.identity(),this;let r=On.set(n[0],n[1],n[2]).length(),a=On.set(n[4],n[5],n[6]).length(),o=On.set(n[8],n[9],n[10]).length();if(s<0)r=-r;yi.copy(this);let l=1/r,h=1/a,u=1/o;return yi.elements[0]*=l,yi.elements[1]*=l,yi.elements[2]*=l,yi.elements[4]*=h,yi.elements[5]*=h,yi.elements[6]*=h,yi.elements[8]*=u,yi.elements[9]*=u,yi.elements[10]*=u,e.setFromRotationMatrix(yi),i.x=r,i.y=a,i.z=o,this}makePerspective(t,e,i,n,s,r,a=2000,o=!1){let l=this.elements,h=2*s/(e-t),u=2*s/(i-n),d=(e+t)/(e-t),c=(i+n)/(i-n),p,y;if(o)p=s/(r-s),y=r*s/(r-s);else if(a===2000)p=-(r+s)/(r-s),y=-2*r*s/(r-s);else if(a===2001)p=-r/(r-s),y=-r*s/(r-s);else throw Error("THREE.Matrix4.makePerspective(): Invalid coordinate system: "+a);return l[0]=h,l[4]=0,l[8]=d,l[12]=0,l[1]=0,l[5]=u,l[9]=c,l[13]=0,l[2]=0,l[6]=0,l[10]=p,l[14]=y,l[3]=0,l[7]=0,l[11]=-1,l[15]=0,this}makeOrthographic(t,e,i,n,s,r,a=2000,o=!1){let l=this.elements,h=2/(e-t),u=2/(i-n),d=-(e+t)/(e-t),c=-(i+n)/(i-n),p,y;if(o)p=1/(r-s),y=r/(r-s);else if(a===2000)p=-2/(r-s),y=-(r+s)/(r-s);else if(a===2001)p=-1/(r-s),y=-s/(r-s);else throw Error("THREE.Matrix4.makeOrthographic(): Invalid coordinate system: "+a);return l[0]=h,l[4]=0,l[8]=0,l[12]=d,l[1]=0,l[5]=u,l[9]=0,l[13]=c,l[2]=0,l[6]=0,l[10]=p,l[14]=y,l[3]=0,l[7]=0,l[11]=0,l[15]=1,this}equals(t){let e=this.elements,i=t.elements;for(let n=0;n<16;n++)if(e[n]!==i[n])return!1;return!0}fromArray(t,e=0){for(let i=0;i<16;i++)this.elements[i]=t[i+e];return this}toArray(t=[],e=0){let i=this.elements;return t[e]=i[0],t[e+1]=i[1],t[e+2]=i[2],t[e+3]=i[3],t[e+4]=i[4],t[e+5]=i[5],t[e+6]=i[6],t[e+7]=i[7],t[e+8]=i[8],t[e+9]=i[9],t[e+10]=i[10],t[e+11]=i[11],t[e+12]=i[12],t[e+13]=i[13],t[e+14]=i[14],t[e+15]=i[15],t}}var On=new w,yi=new Ut,qf=new w(0,0,0),Yf=new w(1,1,1),Ji=new w,Js=new w,ai=new w,Kh=new Ut,jh=new ae;class Xe{constructor(t=0,e=0,i=0,n=Xe.DEFAULT_ORDER){this.isEuler=!0,this._x=t,this._y=e,this._z=i,this._order=n}get x(){return this._x}set x(t){this._x=t,this._onChangeCallback()}get y(){return this._y}set y(t){this._y=t,this._onChangeCallback()}get z(){return this._z}set z(t){this._z=t,this._onChangeCallback()}get order(){return this._order}set order(t){this._order=t,this._onChangeCallback()}set(t,e,i,n=this._order){return this._x=t,this._y=e,this._z=i,this._order=n,this._onChangeCallback(),this}clone(){return new this.constructor(this._x,this._y,this._z,this._order)}copy(t){return this._x=t._x,this._y=t._y,this._z=t._z,this._order=t._order,this._onChangeCallback(),this}setFromRotationMatrix(t,e=this._order,i=!0){let n=t.elements,s=n[0],r=n[4],a=n[8],o=n[1],l=n[5],h=n[9],u=n[2],d=n[6],c=n[10];switch(e){case"XYZ":if(this._y=Math.asin(Xt(a,-1,1)),Math.abs(a)<0.9999999)this._x=Math.atan2(-h,c),this._z=Math.atan2(-r,s);else this._x=Math.atan2(d,l),this._z=0;break;case"YXZ":if(this._x=Math.asin(-Xt(h,-1,1)),Math.abs(h)<0.9999999)this._y=Math.atan2(a,c),this._z=Math.atan2(o,l);else this._y=Math.atan2(-u,s),this._z=0;break;case"ZXY":if(this._x=Math.asin(Xt(d,-1,1)),Math.abs(d)<0.9999999)this._y=Math.atan2(-u,c),this._z=Math.atan2(-r,l);else this._y=0,this._z=Math.atan2(o,s);break;case"ZYX":if(this._y=Math.asin(-Xt(u,-1,1)),Math.abs(u)<0.9999999)this._x=Math.atan2(d,c),this._z=Math.atan2(o,s);else this._x=0,this._z=Math.atan2(-r,l);break;case"YZX":if(this._z=Math.asin(Xt(o,-1,1)),Math.abs(o)<0.9999999)this._x=Math.atan2(-h,l),this._y=Math.atan2(-u,s);else this._x=0,this._y=Math.atan2(a,c);break;case"XZY":if(this._z=Math.asin(-Xt(r,-1,1)),Math.abs(r)<0.9999999)this._x=Math.atan2(d,l),this._y=Math.atan2(a,s);else this._x=Math.atan2(-h,c),this._y=0;break;default:Pt("Euler: .setFromRotationMatrix() encountered an unknown order: "+e)}if(this._order=e,i===!0)this._onChangeCallback();return this}setFromQuaternion(t,e,i){return Kh.makeRotationFromQuaternion(t),this.setFromRotationMatrix(Kh,e,i)}setFromVector3(t,e=this._order){return this.set(t.x,t.y,t.z,e)}reorder(t){return jh.setFromEuler(this),this.setFromQuaternion(jh,t)}equals(t){return t._x===this._x&&t._y===this._y&&t._z===this._z&&t._order===this._order}fromArray(t){if(this._x=t[0],this._y=t[1],this._z=t[2],t[3]!==void 0)this._order=t[3];return this._onChangeCallback(),this}toArray(t=[],e=0){return t[e]=this._x,t[e+1]=this._y,t[e+2]=this._z,t[e+3]=this._order,t}_onChange(t){return this._onChangeCallback=t,this}_onChangeCallback(){}*[Symbol.iterator](){yield this._x,yield this._y,yield this._z,yield this._order}}Xe.DEFAULT_ORDER="XYZ";class Ir{constructor(){this.mask=1}set(t){this.mask=(1<<t|0)>>>0}enable(t){this.mask|=1<<t|0}enableAll(){this.mask=-1}toggle(t){this.mask^=1<<t|0}disable(t){this.mask&=~(1<<t|0)}disableAll(){this.mask=0}test(t){return(this.mask&t.mask)!==0}isEnabled(t){return(this.mask&(1<<t|0))!==0}}var Zf=0,Qh=new w,Bn=new ae,Di=new Ut,Ks=new w,xs=new w,$f=new w,Jf=new ae,tc=new w(1,0,0),ec=new w(0,1,0),ic=new w(0,0,1),nc={type:"added"},Kf={type:"removed"},zn={type:"childadded",child:null},Ea={type:"childremoved",child:null};class $e extends Vi{constructor(){super();this.isObject3D=!0,Object.defineProperty(this,"id",{value:Zf++}),this.uuid=es(),this.name="",this.type="Object3D",this.parent=null,this.children=[],this.up=$e.DEFAULT_UP.clone();let t=new w,e=new Xe,i=new ae,n=new w(1,1,1);function s(){i.setFromEuler(e,!1)}function r(){e.setFromQuaternion(i,void 0,!1)}e._onChange(s),i._onChange(r),Object.defineProperties(this,{position:{configurable:!0,enumerable:!0,value:t},rotation:{configurable:!0,enumerable:!0,value:e},quaternion:{configurable:!0,enumerable:!0,value:i},scale:{configurable:!0,enumerable:!0,value:n},modelViewMatrix:{value:new Ut},normalMatrix:{value:new Ot}}),this.matrix=new Ut,this.matrixWorld=new Ut,this.matrixAutoUpdate=$e.DEFAULT_MATRIX_AUTO_UPDATE,this.matrixWorldAutoUpdate=$e.DEFAULT_MATRIX_WORLD_AUTO_UPDATE,this.matrixWorldNeedsUpdate=!1,this.layers=new Ir,this.visible=!0,this.castShadow=!1,this.receiveShadow=!1,this.frustumCulled=!0,this.renderOrder=0,this.animations=[],this.customDepthMaterial=void 0,this.customDistanceMaterial=void 0,this.static=!1,this.userData={},this.pivot=null}onBeforeShadow(){}onAfterShadow(){}onBeforeRender(){}onAfterRender(){}applyMatrix4(t){if(this.matrixAutoUpdate)this.updateMatrix();this.matrix.premultiply(t),this.matrix.decompose(this.position,this.quaternion,this.scale)}applyQuaternion(t){return this.quaternion.premultiply(t),this}setRotationFromAxisAngle(t,e){this.quaternion.setFromAxisAngle(t,e)}setRotationFromEuler(t){this.quaternion.setFromEuler(t,!0)}setRotationFromMatrix(t){this.quaternion.setFromRotationMatrix(t)}setRotationFromQuaternion(t){this.quaternion.copy(t)}rotateOnAxis(t,e){return Bn.setFromAxisAngle(t,e),this.quaternion.multiply(Bn),this}rotateOnWorldAxis(t,e){return Bn.setFromAxisAngle(t,e),this.quaternion.premultiply(Bn),this}rotateX(t){return this.rotateOnAxis(tc,t)}rotateY(t){return this.rotateOnAxis(ec,t)}rotateZ(t){return this.rotateOnAxis(ic,t)}translateOnAxis(t,e){return Qh.copy(t).applyQuaternion(this.quaternion),this.position.add(Qh.multiplyScalar(e)),this}translateX(t){return this.translateOnAxis(tc,t)}translateY(t){return this.translateOnAxis(ec,t)}translateZ(t){return this.translateOnAxis(ic,t)}localToWorld(t){return this.updateWorldMatrix(!0,!1),t.applyMatrix4(this.matrixWorld)}worldToLocal(t){return this.updateWorldMatrix(!0,!1),t.applyMatrix4(Di.copy(this.matrixWorld).invert())}lookAt(t,e,i){if(t.isVector3)Ks.copy(t);else Ks.set(t,e,i);let n=this.parent;if(this.updateWorldMatrix(!0,!1),xs.setFromMatrixPosition(this.matrixWorld),this.isCamera||this.isLight)Di.lookAt(xs,Ks,this.up);else Di.lookAt(Ks,xs,this.up);if(this.quaternion.setFromRotationMatrix(Di),n)Di.extractRotation(n.matrixWorld),Bn.setFromRotationMatrix(Di),this.quaternion.premultiply(Bn.invert())}add(t){if(arguments.length>1){for(let e=0;e<arguments.length;e++)this.add(arguments[e]);return this}if(t===this)return Dt("Object3D.add: object can't be added as a child of itself.",t),this;if(t&&t.isObject3D)t.removeFromParent(),t.parent=this,this.children.push(t),t.dispatchEvent(nc),zn.child=t,this.dispatchEvent(zn),zn.child=null;else Dt("Object3D.add: object not an instance of THREE.Object3D.",t);return this}remove(t){if(arguments.length>1){for(let i=0;i<arguments.length;i++)this.remove(arguments[i]);return this}let e=this.children.indexOf(t);if(e!==-1)t.parent=null,this.children.splice(e,1),t.dispatchEvent(Kf),Ea.child=t,this.dispatchEvent(Ea),Ea.child=null;return this}removeFromParent(){let t=this.parent;if(t!==null)t.remove(this);return this}clear(){return this.remove(...this.children)}attach(t){if(this.updateWorldMatrix(!0,!1),Di.copy(this.matrixWorld).invert(),t.parent!==null)t.parent.updateWorldMatrix(!0,!1),Di.multiply(t.parent.matrixWorld);return t.applyMatrix4(Di),t.removeFromParent(),t.parent=this,this.children.push(t),t.updateWorldMatrix(!1,!0),t.dispatchEvent(nc),zn.child=t,this.dispatchEvent(zn),zn.child=null,this}getObjectById(t){return this.getObjectByProperty("id",t)}getObjectByName(t){return this.getObjectByProperty("name",t)}getObjectByProperty(t,e){if(this[t]===e)return this;for(let i=0,n=this.children.length;i<n;i++){let r=this.children[i].getObjectByProperty(t,e);if(r!==void 0)return r}return}getObjectsByProperty(t,e,i=[]){if(this[t]===e)i.push(this);let n=this.children;for(let s=0,r=n.length;s<r;s++)n[s].getObjectsByProperty(t,e,i);return i}getWorldPosition(t){return this.updateWorldMatrix(!0,!1),t.setFromMatrixPosition(this.matrixWorld)}getWorldQuaternion(t){return this.updateWorldMatrix(!0,!1),this.matrixWorld.decompose(xs,t,$f),t}getWorldScale(t){return this.updateWorldMatrix(!0,!1),this.matrixWorld.decompose(xs,Jf,t),t}getWorldDirection(t){this.updateWorldMatrix(!0,!1);let e=this.matrixWorld.elements;return t.set(e[8],e[9],e[10]).normalize()}raycast(){}traverse(t){t(this);let e=this.children;for(let i=0,n=e.length;i<n;i++)e[i].traverse(t)}traverseVisible(t){if(this.visible===!1)return;t(this);let e=this.children;for(let i=0,n=e.length;i<n;i++)e[i].traverseVisible(t)}traverseAncestors(t){let e=this.parent;if(e!==null)t(e),e.traverseAncestors(t)}updateMatrix(){this.matrix.compose(this.position,this.quaternion,this.scale);let t=this.pivot;if(t!==null){let{x:e,y:i,z:n}=t,s=this.matrix.elements;s[12]+=e-s[0]*e-s[4]*i-s[8]*n,s[13]+=i-s[1]*e-s[5]*i-s[9]*n,s[14]+=n-s[2]*e-s[6]*i-s[10]*n}this.matrixWorldNeedsUpdate=!0}updateMatrixWorld(t){if(this.matrixAutoUpdate)this.updateMatrix();if(this.matrixWorldNeedsUpdate||t){if(this.matrixWorldAutoUpdate===!0)if(this.parent===null)this.matrixWorld.copy(this.matrix);else this.matrixWorld.multiplyMatrices(this.parent.matrixWorld,this.matrix);this.matrixWorldNeedsUpdate=!1,t=!0}let e=this.children;for(let i=0,n=e.length;i<n;i++)e[i].updateMatrixWorld(t)}updateWorldMatrix(t,e,i=!1){let n=this.parent;if(t===!0&&n!==null)n.updateWorldMatrix(!0,!1);if(this.matrixAutoUpdate)this.updateMatrix();if(this.matrixWorldNeedsUpdate||i){if(this.matrixWorldAutoUpdate===!0)if(this.parent===null)this.matrixWorld.copy(this.matrix);else this.matrixWorld.multiplyMatrices(this.parent.matrixWorld,this.matrix);this.matrixWorldNeedsUpdate=!1,i=!0}if(e===!0){let s=this.children;for(let r=0,a=s.length;r<a;r++)s[r].updateWorldMatrix(!1,!0,i)}}toJSON(t){let e=t===void 0||typeof t==="string",i={};if(e)t={geometries:{},materials:{},textures:{},images:{},shapes:{},skeletons:{},animations:{},nodes:{}},i.metadata={version:4.7,type:"Object",generator:"Object3D.toJSON"};let n={};if(n.uuid=this.uuid,n.type=this.type,this.name!=="")n.name=this.name;if(this.castShadow===!0)n.castShadow=!0;if(this.receiveShadow===!0)n.receiveShadow=!0;if(this.visible===!1)n.visible=!1;if(this.frustumCulled===!1)n.frustumCulled=!1;if(this.renderOrder!==0)n.renderOrder=this.renderOrder;if(this.static!==!1)n.static=this.static;if(Object.keys(this.userData).length>0)n.userData=this.userData;if(n.layers=this.layers.mask,n.matrix=this.matrix.toArray(),n.up=this.up.toArray(),this.pivot!==null)n.pivot=this.pivot.toArray();if(this.matrixAutoUpdate===!1)n.matrixAutoUpdate=!1;if(this.morphTargetDictionary!==void 0)n.morphTargetDictionary=Object.assign({},this.morphTargetDictionary);if(this.morphTargetInfluences!==void 0)n.morphTargetInfluences=this.morphTargetInfluences.slice();if(this.isInstancedMesh){if(n.type="InstancedMesh",n.count=this.count,n.instanceMatrix=this.instanceMatrix.toJSON(),this.instanceColor!==null)n.instanceColor=this.instanceColor.toJSON()}if(this.isBatchedMesh){if(n.type="BatchedMesh",n.perObjectFrustumCulled=this.perObjectFrustumCulled,n.sortObjects=this.sortObjects,n.drawRanges=this._drawRanges,n.reservedRanges=this._reservedRanges,n.geometryInfo=this._geometryInfo.map((a)=>({...a,boundingBox:a.boundingBox?a.boundingBox.toJSON():void 0,boundingSphere:a.boundingSphere?a.boundingSphere.toJSON():void 0})),n.instanceInfo=this._instanceInfo.map((a)=>({...a})),n.availableInstanceIds=this._availableInstanceIds.slice(),n.availableGeometryIds=this._availableGeometryIds.slice(),n.nextIndexStart=this._nextIndexStart,n.nextVertexStart=this._nextVertexStart,n.geometryCount=this._geometryCount,n.maxInstanceCount=this._maxInstanceCount,n.maxVertexCount=this._maxVertexCount,n.maxIndexCount=this._maxIndexCount,n.geometryInitialized=this._geometryInitialized,n.matricesTexture=this._matricesTexture.toJSON(t),n.indirectTexture=this._indirectTexture.toJSON(t),this._colorsTexture!==null)n.colorsTexture=this._colorsTexture.toJSON(t);if(this.boundingSphere!==null)n.boundingSphere=this.boundingSphere.toJSON();if(this.boundingBox!==null)n.boundingBox=this.boundingBox.toJSON()}function s(a,o){if(a[o.uuid]===void 0)a[o.uuid]=o.toJSON(t);return o.uuid}if(this.isScene){if(this.background){if(this.background.isColor)n.background=this.background.toJSON();else if(this.background.isTexture)n.background=this.background.toJSON(t).uuid}if(this.environment&&this.environment.isTexture&&this.environment.isRenderTargetTexture!==!0)n.environment=this.environment.toJSON(t).uuid}else if(this.isMesh||this.isLine||this.isPoints){n.geometry=s(t.geometries,this.geometry);let a=this.geometry.parameters;if(a!==void 0&&a.shapes!==void 0){let o=a.shapes;if(Array.isArray(o))for(let l=0,h=o.length;l<h;l++){let u=o[l];s(t.shapes,u)}else s(t.shapes,o)}}if(this.isSkinnedMesh){if(n.bindMode=this.bindMode,n.bindMatrix=this.bindMatrix.toArray(),this.skeleton!==void 0)s(t.skeletons,this.skeleton),n.skeleton=this.skeleton.uuid}if(this.material!==void 0)if(Array.isArray(this.material)){let a=[];for(let o=0,l=this.material.length;o<l;o++)a.push(s(t.materials,this.material[o]));n.material=a}else n.material=s(t.materials,this.material);if(this.children.length>0){n.children=[];for(let a=0;a<this.children.length;a++)n.children.push(this.children[a].toJSON(t).object)}if(this.animations.length>0){n.animations=[];for(let a=0;a<this.animations.length;a++){let o=this.animations[a];n.animations.push(s(t.animations,o))}}if(e){let a=r(t.geometries),o=r(t.materials),l=r(t.textures),h=r(t.images),u=r(t.shapes),d=r(t.skeletons),c=r(t.animations),p=r(t.nodes);if(a.length>0)i.geometries=a;if(o.length>0)i.materials=o;if(l.length>0)i.textures=l;if(h.length>0)i.images=h;if(u.length>0)i.shapes=u;if(d.length>0)i.skeletons=d;if(c.length>0)i.animations=c;if(p.length>0)i.nodes=p}return i.object=n,i;function r(a){let o=[];for(let l in a){let h=a[l];delete h.metadata,o.push(h)}return o}}clone(t){return new this.constructor().copy(this,t)}copy(t,e=!0){if(this.name=t.name,this.up.copy(t.up),this.position.copy(t.position),this.rotation.order=t.rotation.order,this.quaternion.copy(t.quaternion),this.scale.copy(t.scale),this.pivot=t.pivot!==null?t.pivot.clone():null,this.matrix.copy(t.matrix),this.matrixWorld.copy(t.matrixWorld),this.matrixAutoUpdate=t.matrixAutoUpdate,this.matrixWorldAutoUpdate=t.matrixWorldAutoUpdate,this.matrixWorldNeedsUpdate=t.matrixWorldNeedsUpdate,this.layers.mask=t.layers.mask,this.visible=t.visible,this.castShadow=t.castShadow,this.receiveShadow=t.receiveShadow,this.frustumCulled=t.frustumCulled,this.renderOrder=t.renderOrder,this.static=t.static,this.animations=t.animations.slice(),this.userData=JSON.parse(JSON.stringify(t.userData)),e===!0)for(let i=0;i<t.children.length;i++){let n=t.children[i];this.add(n.clone())}return this}}$e.DEFAULT_UP=new w(0,1,0);$e.DEFAULT_MATRIX_AUTO_UPDATE=!0;$e.DEFAULT_MATRIX_WORLD_AUTO_UPDATE=!0;class fi extends $e{constructor(){super();this.isGroup=!0,this.type="Group"}}var jf={type:"move"};class Cs{constructor(){this._targetRay=null,this._grip=null,this._hand=null}getHandSpace(){if(this._hand===null)this._hand=new fi,this._hand.matrixAutoUpdate=!1,this._hand.visible=!1,this._hand.joints={},this._hand.inputState={pinching:!1};return this._hand}getTargetRaySpace(){if(this._targetRay===null)this._targetRay=new fi,this._targetRay.matrixAutoUpdate=!1,this._targetRay.visible=!1,this._targetRay.hasLinearVelocity=!1,this._targetRay.linearVelocity=new w,this._targetRay.hasAngularVelocity=!1,this._targetRay.angularVelocity=new w;return this._targetRay}getGripSpace(){if(this._grip===null)this._grip=new fi,this._grip.matrixAutoUpdate=!1,this._grip.visible=!1,this._grip.hasLinearVelocity=!1,this._grip.linearVelocity=new w,this._grip.hasAngularVelocity=!1,this._grip.angularVelocity=new w,this._grip.eventsEnabled=!1;return this._grip}dispatchEvent(t){if(this._targetRay!==null)this._targetRay.dispatchEvent(t);if(this._grip!==null)this._grip.dispatchEvent(t);if(this._hand!==null)this._hand.dispatchEvent(t);return this}connect(t){if(t&&t.hand){let e=this._hand;if(e)for(let i of t.hand.values())this._getHandJoint(e,i)}return this.dispatchEvent({type:"connected",data:t}),this}disconnect(t){if(this.dispatchEvent({type:"disconnected",data:t}),this._targetRay!==null)this._targetRay.visible=!1;if(this._grip!==null)this._grip.visible=!1;if(this._hand!==null)this._hand.visible=!1;return this}update(t,e,i){let n=null,s=null,r=null,a=this._targetRay,o=this._grip,l=this._hand;if(t&&e.session.visibilityState!=="visible-blurred"){if(l&&t.hand){r=!0;for(let y of t.hand.values()){let M=e.getJointPose(y,i),m=this._getHandJoint(l,y);if(M!==null)m.matrix.fromArray(M.transform.matrix),m.matrix.decompose(m.position,m.rotation,m.scale),m.matrixWorldNeedsUpdate=!0,m.jointRadius=M.radius;m.visible=M!==null}let h=l.joints["index-finger-tip"],u=l.joints["thumb-tip"],d=h.position.distanceTo(u.position),c=0.02,p=0.005;if(l.inputState.pinching&&d>c+p)l.inputState.pinching=!1,this.dispatchEvent({type:"pinchend",handedness:t.handedness,target:this});else if(!l.inputState.pinching&&d<=c-p)l.inputState.pinching=!0,this.dispatchEvent({type:"pinchstart",handedness:t.handedness,target:this})}else if(o!==null&&t.gripSpace){if(s=e.getPose(t.gripSpace,i),s!==null){if(o.matrix.fromArray(s.transform.matrix),o.matrix.decompose(o.position,o.rotation,o.scale),o.matrixWorldNeedsUpdate=!0,s.linearVelocity)o.hasLinearVelocity=!0,o.linearVelocity.copy(s.linearVelocity);else o.hasLinearVelocity=!1;if(s.angularVelocity)o.hasAngularVelocity=!0,o.angularVelocity.copy(s.angularVelocity);else o.hasAngularVelocity=!1;if(o.eventsEnabled)o.dispatchEvent({type:"gripUpdated",data:t,target:this})}}if(a!==null){if(n=e.getPose(t.targetRaySpace,i),n===null&&s!==null)n=s;if(n!==null){if(a.matrix.fromArray(n.transform.matrix),a.matrix.decompose(a.position,a.rotation,a.scale),a.matrixWorldNeedsUpdate=!0,n.linearVelocity)a.hasLinearVelocity=!0,a.linearVelocity.copy(n.linearVelocity);else a.hasLinearVelocity=!1;if(n.angularVelocity)a.hasAngularVelocity=!0,a.angularVelocity.copy(n.angularVelocity);else a.hasAngularVelocity=!1;this.dispatchEvent(jf)}}}if(a!==null)a.visible=n!==null;if(o!==null)o.visible=s!==null;if(l!==null)l.visible=r!==null;return this}_getHandJoint(t,e){if(t.joints[e.jointName]===void 0){let i=new fi;i.matrixAutoUpdate=!1,i.visible=!1,t.joints[e.jointName]=i,t.add(i)}return t.joints[e.jointName]}}var bu={aliceblue:15792383,antiquewhite:16444375,aqua:65535,aquamarine:8388564,azure:15794175,beige:16119260,bisque:16770244,black:0,blanchedalmond:16772045,blue:255,blueviolet:9055202,brown:10824234,burlywood:14596231,cadetblue:6266528,chartreuse:8388352,chocolate:13789470,coral:16744272,cornflowerblue:6591981,cornsilk:16775388,crimson:14423100,cyan:65535,darkblue:139,darkcyan:35723,darkgoldenrod:12092939,darkgray:11119017,darkgreen:25600,darkgrey:11119017,darkkhaki:12433259,darkmagenta:9109643,darkolivegreen:5597999,darkorange:16747520,darkorchid:10040012,darkred:9109504,darksalmon:15308410,darkseagreen:9419919,darkslateblue:4734347,darkslategray:3100495,darkslategrey:3100495,darkturquoise:52945,darkviolet:9699539,deeppink:16716947,deepskyblue:49151,dimgray:6908265,dimgrey:6908265,dodgerblue:2003199,firebrick:11674146,floralwhite:16775920,forestgreen:2263842,fuchsia:16711935,gainsboro:14474460,ghostwhite:16316671,gold:16766720,goldenrod:14329120,gray:8421504,green:32768,greenyellow:11403055,grey:8421504,honeydew:15794160,hotpink:16738740,indianred:13458524,indigo:4915330,ivory:16777200,khaki:15787660,lavender:15132410,lavenderblush:16773365,lawngreen:8190976,lemonchiffon:16775885,lightblue:11393254,lightcoral:15761536,lightcyan:14745599,lightgoldenrodyellow:16448210,lightgray:13882323,lightgreen:9498256,lightgrey:13882323,lightpink:16758465,lightsalmon:16752762,lightseagreen:2142890,lightskyblue:8900346,lightslategray:7833753,lightslategrey:7833753,lightsteelblue:11584734,lightyellow:16777184,lime:65280,limegreen:3329330,linen:16445670,magenta:16711935,maroon:8388608,mediumaquamarine:6737322,mediumblue:205,mediumorchid:12211667,mediumpurple:9662683,mediumseagreen:3978097,mediumslateblue:8087790,mediumspringgreen:64154,mediumturquoise:4772300,mediumvioletred:13047173,midnightblue:1644912,mintcream:16121850,mistyrose:16770273,moccasin:16770229,navajowhite:16768685,navy:128,oldlace:16643558,olive:8421376,olivedrab:7048739,orange:16753920,orangered:16729344,orchid:14315734,palegoldenrod:15657130,palegreen:10025880,paleturquoise:11529966,palevioletred:14381203,papayawhip:16773077,peachpuff:16767673,peru:13468991,pink:16761035,plum:14524637,powderblue:11591910,purple:8388736,rebeccapurple:6697881,red:16711680,rosybrown:12357519,royalblue:4286945,saddlebrown:9127187,salmon:16416882,sandybrown:16032864,seagreen:3050327,seashell:16774638,sienna:10506797,silver:12632256,skyblue:8900331,slateblue:6970061,slategray:7372944,slategrey:7372944,snow:16775930,springgreen:65407,steelblue:4620980,tan:13808780,teal:32896,thistle:14204888,tomato:16737095,turquoise:4251856,violet:15631086,wheat:16113331,white:16777215,whitesmoke:16119285,yellow:16776960,yellowgreen:10145074},Ki={h:0,s:0,l:0},js={h:0,s:0,l:0};function Ta(t,e,i){if(i<0)i+=1;if(i>1)i-=1;if(i<0.16666666666666666)return t+(e-t)*6*i;if(i<0.5)return e;if(i<0.6666666666666666)return t+(e-t)*6*(0.6666666666666666-i);return t}class Gt{constructor(t,e,i){return this.isColor=!0,this.r=1,this.g=1,this.b=1,this.set(t,e,i)}set(t,e,i){if(e===void 0&&i===void 0){let n=t;if(n&&n.isColor)this.copy(n);else if(typeof n==="number")this.setHex(n);else if(typeof n==="string")this.setStyle(n)}else this.setRGB(t,e,i);return this}setScalar(t){return this.r=t,this.g=t,this.b=t,this}setHex(t,e="srgb"){return t=Math.floor(t),this.r=(t>>16&255)/255,this.g=(t>>8&255)/255,this.b=(t&255)/255,$t.colorSpaceToWorking(this,e),this}setRGB(t,e,i,n=$t.workingColorSpace){return this.r=t,this.g=e,this.b=i,$t.colorSpaceToWorking(this,n),this}setHSL(t,e,i,n=$t.workingColorSpace){if(t=Hf(t,1),e=Xt(e,0,1),i=Xt(i,0,1),e===0)this.r=this.g=this.b=i;else{let s=i<=0.5?i*(1+e):i+e-i*e,r=2*i-s;this.r=Ta(r,s,t+0.3333333333333333),this.g=Ta(r,s,t),this.b=Ta(r,s,t-0.3333333333333333)}return $t.colorSpaceToWorking(this,n),this}setStyle(t,e="srgb"){function i(s){if(s===void 0)return;if(parseFloat(s)<1)Pt("Color: Alpha component of "+t+" will be ignored.")}let n;if(n=/^(\w+)\(([^\)]*)\)/.exec(t)){let s,r=n[1],a=n[2];switch(r){case"rgb":case"rgba":if(s=/^\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(?:,\s*(\d*\.?\d+)\s*)?$/.exec(a))return i(s[4]),this.setRGB(Math.min(255,parseInt(s[1],10))/255,Math.min(255,parseInt(s[2],10))/255,Math.min(255,parseInt(s[3],10))/255,e);if(s=/^\s*(\d+)\%\s*,\s*(\d+)\%\s*,\s*(\d+)\%\s*(?:,\s*(\d*\.?\d+)\s*)?$/.exec(a))return i(s[4]),this.setRGB(Math.min(100,parseInt(s[1],10))/100,Math.min(100,parseInt(s[2],10))/100,Math.min(100,parseInt(s[3],10))/100,e);break;case"hsl":case"hsla":if(s=/^\s*(\d*\.?\d+)\s*,\s*(\d*\.?\d+)\%\s*,\s*(\d*\.?\d+)\%\s*(?:,\s*(\d*\.?\d+)\s*)?$/.exec(a))return i(s[4]),this.setHSL(parseFloat(s[1])/360,parseFloat(s[2])/100,parseFloat(s[3])/100,e);break;default:Pt("Color: Unknown color model "+t)}}else if(n=/^\#([A-Fa-f\d]+)$/.exec(t)){let s=n[1],r=s.length;if(r===3)return this.setRGB(parseInt(s.charAt(0),16)/15,parseInt(s.charAt(1),16)/15,parseInt(s.charAt(2),16)/15,e);else if(r===6)return this.setHex(parseInt(s,16),e);else Pt("Color: Invalid hex color "+t)}else if(t&&t.length>0)return this.setColorName(t,e);return this}setColorName(t,e="srgb"){let i=bu[t.toLowerCase()];if(i!==void 0)this.setHex(i,e);else Pt("Color: Unknown color "+t);return this}clone(){return new this.constructor(this.r,this.g,this.b)}copy(t){return this.r=t.r,this.g=t.g,this.b=t.b,this}copySRGBToLinear(t){return this.r=ki(t.r),this.g=ki(t.g),this.b=ki(t.b),this}copyLinearToSRGB(t){return this.r=Zn(t.r),this.g=Zn(t.g),this.b=Zn(t.b),this}convertSRGBToLinear(){return this.copySRGBToLinear(this),this}convertLinearToSRGB(){return this.copyLinearToSRGB(this),this}getHex(t="srgb"){return $t.workingToColorSpace(Ve.copy(this),t),Math.round(Xt(Ve.r*255,0,255))*65536+Math.round(Xt(Ve.g*255,0,255))*256+Math.round(Xt(Ve.b*255,0,255))}getHexString(t="srgb"){return("000000"+this.getHex(t).toString(16)).slice(-6)}getHSL(t,e=$t.workingColorSpace){$t.workingToColorSpace(Ve.copy(this),e);let{r:i,g:n,b:s}=Ve,r=Math.max(i,n,s),a=Math.min(i,n,s),o,l,h=(a+r)/2;if(a===r)o=0,l=0;else{let u=r-a;switch(l=h<=0.5?u/(r+a):u/(2-r-a),r){case i:o=(n-s)/u+(n<s?6:0);break;case n:o=(s-i)/u+2;break;case s:o=(i-n)/u+4;break}o/=6}return t.h=o,t.s=l,t.l=h,t}getRGB(t,e=$t.workingColorSpace){return $t.workingToColorSpace(Ve.copy(this),e),t.r=Ve.r,t.g=Ve.g,t.b=Ve.b,t}getStyle(t="srgb"){$t.workingToColorSpace(Ve.copy(this),t);let{r:e,g:i,b:n}=Ve;if(t!=="srgb")return`color(${t} ${e.toFixed(3)} ${i.toFixed(3)} ${n.toFixed(3)})`;return`rgb(${Math.round(e*255)},${Math.round(i*255)},${Math.round(n*255)})`}offsetHSL(t,e,i){return this.getHSL(Ki),this.setHSL(Ki.h+t,Ki.s+e,Ki.l+i)}add(t){return this.r+=t.r,this.g+=t.g,this.b+=t.b,this}addColors(t,e){return this.r=t.r+e.r,this.g=t.g+e.g,this.b=t.b+e.b,this}addScalar(t){return this.r+=t,this.g+=t,this.b+=t,this}sub(t){return this.r=Math.max(0,this.r-t.r),this.g=Math.max(0,this.g-t.g),this.b=Math.max(0,this.b-t.b),this}multiply(t){return this.r*=t.r,this.g*=t.g,this.b*=t.b,this}multiplyScalar(t){return this.r*=t,this.g*=t,this.b*=t,this}lerp(t,e){return this.r+=(t.r-this.r)*e,this.g+=(t.g-this.g)*e,this.b+=(t.b-this.b)*e,this}lerpColors(t,e,i){return this.r=t.r+(e.r-t.r)*i,this.g=t.g+(e.g-t.g)*i,this.b=t.b+(e.b-t.b)*i,this}lerpHSL(t,e){this.getHSL(Ki),t.getHSL(js);let i=va(Ki.h,js.h,e),n=va(Ki.s,js.s,e),s=va(Ki.l,js.l,e);return this.setHSL(i,n,s),this}setFromVector3(t){return this.r=t.x,this.g=t.y,this.b=t.z,this}applyMatrix3(t){let e=this.r,i=this.g,n=this.b,s=t.elements;return this.r=s[0]*e+s[3]*i+s[6]*n,this.g=s[1]*e+s[4]*i+s[7]*n,this.b=s[2]*e+s[5]*i+s[8]*n,this}equals(t){return t.r===this.r&&t.g===this.g&&t.b===this.b}fromArray(t,e=0){return this.r=t[e],this.g=t[e+1],this.b=t[e+2],this}toArray(t=[],e=0){return t[e]=this.r,t[e+1]=this.g,t[e+2]=this.b,t}fromBufferAttribute(t,e){return this.r=t.getX(e),this.g=t.getY(e),this.b=t.getZ(e),this}toJSON(){return this.getHex()}*[Symbol.iterator](){yield this.r,yield this.g,yield this.b}}var Ve=new Gt;Gt.NAMES=bu;class Lr extends $e{constructor(){super();if(this.isScene=!0,this.type="Scene",this.background=null,this.environment=null,this.fog=null,this.backgroundBlurriness=0,this.backgroundIntensity=1,this.backgroundRotation=new Xe,this.environmentIntensity=1,this.environmentRotation=new Xe,this.overrideMaterial=null,typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("observe",{detail:this}))}copy(t,e){if(super.copy(t,e),t.background!==null)this.background=t.background.clone();if(t.environment!==null)this.environment=t.environment.clone();if(t.fog!==null)this.fog=t.fog.clone();if(this.backgroundBlurriness=t.backgroundBlurriness,this.backgroundIntensity=t.backgroundIntensity,this.backgroundRotation.copy(t.backgroundRotation),this.environmentIntensity=t.environmentIntensity,this.environmentRotation.copy(t.environmentRotation),t.overrideMaterial!==null)this.overrideMaterial=t.overrideMaterial.clone();return this.matrixAutoUpdate=t.matrixAutoUpdate,this}toJSON(t){let e=super.toJSON(t);if(this.fog!==null)e.object.fog=this.fog.toJSON();if(this.backgroundBlurriness>0)e.object.backgroundBlurriness=this.backgroundBlurriness;if(this.backgroundIntensity!==1)e.object.backgroundIntensity=this.backgroundIntensity;if(e.object.backgroundRotation=this.backgroundRotation.toArray(),this.environmentIntensity!==1)e.object.environmentIntensity=this.environmentIntensity;return e.object.environmentRotation=this.environmentRotation.toArray(),e}}var vi=new w,Ui=new w,Aa=new w,Fi=new w,kn=new w,Gn=new w,sc=new w,Ra=new w,Ca=new w,Pa=new w,Ia=new ee,La=new ee,Na=new ee;class di{constructor(t=new w,e=new w,i=new w){this.a=t,this.b=e,this.c=i}static getNormal(t,e,i,n){n.subVectors(i,e),vi.subVectors(t,e),n.cross(vi);let s=n.lengthSq();if(s>0)return n.multiplyScalar(1/Math.sqrt(s));return n.set(0,0,0)}static getBarycoord(t,e,i,n,s){vi.subVectors(n,e),Ui.subVectors(i,e),Aa.subVectors(t,e);let r=vi.dot(vi),a=vi.dot(Ui),o=vi.dot(Aa),l=Ui.dot(Ui),h=Ui.dot(Aa),u=r*l-a*a;if(u===0)return s.set(0,0,0),null;let d=1/u,c=(l*o-a*h)*d,p=(r*h-a*o)*d;return s.set(1-c-p,p,c)}static containsPoint(t,e,i,n){if(this.getBarycoord(t,e,i,n,Fi)===null)return!1;return Fi.x>=0&&Fi.y>=0&&Fi.x+Fi.y<=1}static getInterpolation(t,e,i,n,s,r,a,o){if(this.getBarycoord(t,e,i,n,Fi)===null){if(o.x=0,o.y=0,"z"in o)o.z=0;if("w"in o)o.w=0;return null}return o.setScalar(0),o.addScaledVector(s,Fi.x),o.addScaledVector(r,Fi.y),o.addScaledVector(a,Fi.z),o}static getInterpolatedAttribute(t,e,i,n,s,r){return Ia.setScalar(0),La.setScalar(0),Na.setScalar(0),Ia.fromBufferAttribute(t,e),La.fromBufferAttribute(t,i),Na.fromBufferAttribute(t,n),r.setScalar(0),r.addScaledVector(Ia,s.x),r.addScaledVector(La,s.y),r.addScaledVector(Na,s.z),r}static isFrontFacing(t,e,i,n){return vi.subVectors(i,e),Ui.subVectors(t,e),vi.cross(Ui).dot(n)<0}set(t,e,i){return this.a.copy(t),this.b.copy(e),this.c.copy(i),this}setFromPointsAndIndices(t,e,i,n){return this.a.copy(t[e]),this.b.copy(t[i]),this.c.copy(t[n]),this}setFromAttributeAndIndices(t,e,i,n){return this.a.fromBufferAttribute(t,e),this.b.fromBufferAttribute(t,i),this.c.fromBufferAttribute(t,n),this}clone(){return new this.constructor().copy(this)}copy(t){return this.a.copy(t.a),this.b.copy(t.b),this.c.copy(t.c),this}getArea(){return vi.subVectors(this.c,this.b),Ui.subVectors(this.a,this.b),vi.cross(Ui).length()*0.5}getMidpoint(t){return t.addVectors(this.a,this.b).add(this.c).multiplyScalar(0.3333333333333333)}getNormal(t){return di.getNormal(this.a,this.b,this.c,t)}getPlane(t){return t.setFromCoplanarPoints(this.a,this.b,this.c)}getBarycoord(t,e){return di.getBarycoord(t,this.a,this.b,this.c,e)}getInterpolation(t,e,i,n,s){return di.getInterpolation(t,this.a,this.b,this.c,e,i,n,s)}containsPoint(t){return di.containsPoint(t,this.a,this.b,this.c)}isFrontFacing(t){return di.isFrontFacing(this.a,this.b,this.c,t)}intersectsBox(t){return t.intersectsTriangle(this)}closestPointToPoint(t,e){let i=this.a,n=this.b,s=this.c,r,a;kn.subVectors(n,i),Gn.subVectors(s,i),Ra.subVectors(t,i);let o=kn.dot(Ra),l=Gn.dot(Ra);if(o<=0&&l<=0)return e.copy(i);Ca.subVectors(t,n);let h=kn.dot(Ca),u=Gn.dot(Ca);if(h>=0&&u<=h)return e.copy(n);let d=o*u-h*l;if(d<=0&&o>=0&&h<=0)return r=o/(o-h),e.copy(i).addScaledVector(kn,r);Pa.subVectors(t,s);let c=kn.dot(Pa),p=Gn.dot(Pa);if(p>=0&&c<=p)return e.copy(s);let y=c*l-o*p;if(y<=0&&l>=0&&p<=0)return a=l/(l-p),e.copy(i).addScaledVector(Gn,a);let M=h*p-c*u;if(M<=0&&u-h>=0&&c-p>=0)return sc.subVectors(s,n),a=(u-h)/(u-h+(c-p)),e.copy(n).addScaledVector(sc,a);let m=1/(M+y+d);return r=y*m,a=d*m,e.copy(i).addScaledVector(kn,r).addScaledVector(Gn,a)}equals(t){return t.a.equals(this.a)&&t.b.equals(this.b)&&t.c.equals(this.c)}}class rn{constructor(t=new w(1/0,1/0,1/0),e=new w(-1/0,-1/0,-1/0)){this.isBox3=!0,this.min=t,this.max=e}set(t,e){return this.min.copy(t),this.max.copy(e),this}setFromArray(t){this.makeEmpty();for(let e=0,i=t.length;e<i;e+=3)this.expandByPoint(bi.fromArray(t,e));return this}setFromBufferAttribute(t){this.makeEmpty();for(let e=0,i=t.count;e<i;e++)this.expandByPoint(bi.fromBufferAttribute(t,e));return this}setFromPoints(t){this.makeEmpty();for(let e=0,i=t.length;e<i;e++)this.expandByPoint(t[e]);return this}setFromCenterAndSize(t,e){let i=bi.copy(e).multiplyScalar(0.5);return this.min.copy(t).sub(i),this.max.copy(t).add(i),this}setFromObject(t,e=!1){return this.makeEmpty(),this.expandByObject(t,e)}clone(){return new this.constructor().copy(this)}copy(t){return this.min.copy(t.min),this.max.copy(t.max),this}makeEmpty(){return this.min.x=this.min.y=this.min.z=1/0,this.max.x=this.max.y=this.max.z=-1/0,this}isEmpty(){return this.max.x<this.min.x||this.max.y<this.min.y||this.max.z<this.min.z}getCenter(t){return this.isEmpty()?t.set(0,0,0):t.addVectors(this.min,this.max).multiplyScalar(0.5)}getSize(t){return this.isEmpty()?t.set(0,0,0):t.subVectors(this.max,this.min)}expandByPoint(t){return this.min.min(t),this.max.max(t),this}expandByVector(t){return this.min.sub(t),this.max.add(t),this}expandByScalar(t){return this.min.addScalar(-t),this.max.addScalar(t),this}expandByObject(t,e=!1){t.updateWorldMatrix(!1,!1);let i=t.geometry;if(i!==void 0){let s=i.getAttribute("position");if(e===!0&&s!==void 0&&t.isInstancedMesh!==!0)for(let r=0,a=s.count;r<a;r++){if(t.isMesh===!0)t.getVertexPosition(r,bi);else bi.fromBufferAttribute(s,r);bi.applyMatrix4(t.matrixWorld),this.expandByPoint(bi)}else{if(t.boundingBox!==void 0){if(t.boundingBox===null)t.computeBoundingBox();Qs.copy(t.boundingBox)}else{if(i.boundingBox===null)i.computeBoundingBox();Qs.copy(i.boundingBox)}Qs.applyMatrix4(t.matrixWorld),this.union(Qs)}}let n=t.children;for(let s=0,r=n.length;s<r;s++)this.expandByObject(n[s],e);return this}containsPoint(t){return t.x>=this.min.x&&t.x<=this.max.x&&t.y>=this.min.y&&t.y<=this.max.y&&t.z>=this.min.z&&t.z<=this.max.z}containsBox(t){return this.min.x<=t.min.x&&t.max.x<=this.max.x&&this.min.y<=t.min.y&&t.max.y<=this.max.y&&this.min.z<=t.min.z&&t.max.z<=this.max.z}getParameter(t,e){return e.set((t.x-this.min.x)/(this.max.x-this.min.x),(t.y-this.min.y)/(this.max.y-this.min.y),(t.z-this.min.z)/(this.max.z-this.min.z))}intersectsBox(t){return t.max.x>=this.min.x&&t.min.x<=this.max.x&&t.max.y>=this.min.y&&t.min.y<=this.max.y&&t.max.z>=this.min.z&&t.min.z<=this.max.z}intersectsSphere(t){return this.clampPoint(t.center,bi),bi.distanceToSquared(t.center)<=t.radius*t.radius}intersectsPlane(t){let e,i;if(t.normal.x>0)e=t.normal.x*this.min.x,i=t.normal.x*this.max.x;else e=t.normal.x*this.max.x,i=t.normal.x*this.min.x;if(t.normal.y>0)e+=t.normal.y*this.min.y,i+=t.normal.y*this.max.y;else e+=t.normal.y*this.max.y,i+=t.normal.y*this.min.y;if(t.normal.z>0)e+=t.normal.z*this.min.z,i+=t.normal.z*this.max.z;else e+=t.normal.z*this.max.z,i+=t.normal.z*this.min.z;return e<=-t.constant&&i>=-t.constant}intersectsTriangle(t){if(this.isEmpty())return!1;this.getCenter(_s),tr.subVectors(this.max,_s),Hn.subVectors(t.a,_s),Vn.subVectors(t.b,_s),Wn.subVectors(t.c,_s),ji.subVectors(Vn,Hn),Qi.subVectors(Wn,Vn),mn.subVectors(Hn,Wn);let e=[0,-ji.z,ji.y,0,-Qi.z,Qi.y,0,-mn.z,mn.y,ji.z,0,-ji.x,Qi.z,0,-Qi.x,mn.z,0,-mn.x,-ji.y,ji.x,0,-Qi.y,Qi.x,0,-mn.y,mn.x,0];if(!Da(e,Hn,Vn,Wn,tr))return!1;if(e=[1,0,0,0,1,0,0,0,1],!Da(e,Hn,Vn,Wn,tr))return!1;return er.crossVectors(ji,Qi),e=[er.x,er.y,er.z],Da(e,Hn,Vn,Wn,tr)}clampPoint(t,e){return e.copy(t).clamp(this.min,this.max)}distanceToPoint(t){return this.clampPoint(t,bi).distanceTo(t)}getBoundingSphere(t){if(this.isEmpty())t.makeEmpty();else this.getCenter(t.center),t.radius=this.getSize(bi).length()*0.5;return t}intersect(t){if(this.min.max(t.min),this.max.min(t.max),this.isEmpty())this.makeEmpty();return this}union(t){return this.min.min(t.min),this.max.max(t.max),this}applyMatrix4(t){if(this.isEmpty())return this;return Oi[0].set(this.min.x,this.min.y,this.min.z).applyMatrix4(t),Oi[1].set(this.min.x,this.min.y,this.max.z).applyMatrix4(t),Oi[2].set(this.min.x,this.max.y,this.min.z).applyMatrix4(t),Oi[3].set(this.min.x,this.max.y,this.max.z).applyMatrix4(t),Oi[4].set(this.max.x,this.min.y,this.min.z).applyMatrix4(t),Oi[5].set(this.max.x,this.min.y,this.max.z).applyMatrix4(t),Oi[6].set(this.max.x,this.max.y,this.min.z).applyMatrix4(t),Oi[7].set(this.max.x,this.max.y,this.max.z).applyMatrix4(t),this.setFromPoints(Oi),this}translate(t){return this.min.add(t),this.max.add(t),this}equals(t){return t.min.equals(this.min)&&t.max.equals(this.max)}toJSON(){return{min:this.min.toArray(),max:this.max.toArray()}}fromJSON(t){return this.min.fromArray(t.min),this.max.fromArray(t.max),this}}var Oi=[new w,new w,new w,new w,new w,new w,new w,new w],bi=new w,Qs=new rn,Hn=new w,Vn=new w,Wn=new w,ji=new w,Qi=new w,mn=new w,_s=new w,tr=new w,er=new w,gn=new w;function Da(t,e,i,n,s){for(let r=0,a=t.length-3;r<=a;r+=3){gn.fromArray(t,r);let o=s.x*Math.abs(gn.x)+s.y*Math.abs(gn.y)+s.z*Math.abs(gn.z),l=e.dot(gn),h=i.dot(gn),u=n.dot(gn);if(Math.max(-Math.max(l,h,u),Math.min(l,h,u))>o)return!1}return!0}var Te=new w,ir=new Ft,Qf=0;class Ie extends Vi{constructor(t,e,i=!1){super();if(Array.isArray(t))throw TypeError("THREE.BufferAttribute: array should be a Typed Array.");this.isBufferAttribute=!0,Object.defineProperty(this,"id",{value:Qf++}),this.name="",this.array=t,this.itemSize=e,this.count=t!==void 0?t.length/e:0,this.normalized=i,this.usage=35044,this.updateRanges=[],this.gpuType=1015,this.version=0}onUploadCallback(){}set needsUpdate(t){if(t===!0)this.version++}setUsage(t){return this.usage=t,this}addUpdateRange(t,e){this.updateRanges.push({start:t,count:e})}clearUpdateRanges(){this.updateRanges.length=0}copy(t){return this.name=t.name,this.array=new t.array.constructor(t.array),this.itemSize=t.itemSize,this.count=t.count,this.normalized=t.normalized,this.usage=t.usage,this.gpuType=t.gpuType,this}copyAt(t,e,i){t*=this.itemSize,i*=e.itemSize;for(let n=0,s=this.itemSize;n<s;n++)this.array[t+n]=e.array[i+n];return this}copyArray(t){return this.array.set(t),this}applyMatrix3(t){if(this.itemSize===2)for(let e=0,i=this.count;e<i;e++)ir.fromBufferAttribute(this,e),ir.applyMatrix3(t),this.setXY(e,ir.x,ir.y);else if(this.itemSize===3)for(let e=0,i=this.count;e<i;e++)Te.fromBufferAttribute(this,e),Te.applyMatrix3(t),this.setXYZ(e,Te.x,Te.y,Te.z);return this}applyMatrix4(t){for(let e=0,i=this.count;e<i;e++)Te.fromBufferAttribute(this,e),Te.applyMatrix4(t),this.setXYZ(e,Te.x,Te.y,Te.z);return this}applyNormalMatrix(t){for(let e=0,i=this.count;e<i;e++)Te.fromBufferAttribute(this,e),Te.applyNormalMatrix(t),this.setXYZ(e,Te.x,Te.y,Te.z);return this}transformDirection(t){for(let e=0,i=this.count;e<i;e++)Te.fromBufferAttribute(this,e),Te.transformDirection(t),this.setXYZ(e,Te.x,Te.y,Te.z);return this}set(t,e=0){return this.array.set(t,e),this}getComponent(t,e){let i=this.array[t*this.itemSize+e];if(this.normalized)i=gs(i,this.array);return i}setComponent(t,e,i){if(this.normalized)i=Ke(i,this.array);return this.array[t*this.itemSize+e]=i,this}getX(t){let e=this.array[t*this.itemSize];if(this.normalized)e=gs(e,this.array);return e}setX(t,e){if(this.normalized)e=Ke(e,this.array);return this.array[t*this.itemSize]=e,this}getY(t){let e=this.array[t*this.itemSize+1];if(this.normalized)e=gs(e,this.array);return e}setY(t,e){if(this.normalized)e=Ke(e,this.array);return this.array[t*this.itemSize+1]=e,this}getZ(t){let e=this.array[t*this.itemSize+2];if(this.normalized)e=gs(e,this.array);return e}setZ(t,e){if(this.normalized)e=Ke(e,this.array);return this.array[t*this.itemSize+2]=e,this}getW(t){let e=this.array[t*this.itemSize+3];if(this.normalized)e=gs(e,this.array);return e}setW(t,e){if(this.normalized)e=Ke(e,this.array);return this.array[t*this.itemSize+3]=e,this}setXY(t,e,i){if(t*=this.itemSize,this.normalized)e=Ke(e,this.array),i=Ke(i,this.array);return this.array[t+0]=e,this.array[t+1]=i,this}setXYZ(t,e,i,n){if(t*=this.itemSize,this.normalized)e=Ke(e,this.array),i=Ke(i,this.array),n=Ke(n,this.array);return this.array[t+0]=e,this.array[t+1]=i,this.array[t+2]=n,this}setXYZW(t,e,i,n,s){if(t*=this.itemSize,this.normalized)e=Ke(e,this.array),i=Ke(i,this.array),n=Ke(n,this.array),s=Ke(s,this.array);return this.array[t+0]=e,this.array[t+1]=i,this.array[t+2]=n,this.array[t+3]=s,this}onUpload(t){return this.onUploadCallback=t,this}clone(){return new this.constructor(this.array,this.itemSize).copy(this)}toJSON(){let t={itemSize:this.itemSize,type:this.array.constructor.name,array:Array.from(this.array),normalized:this.normalized};if(this.name!=="")t.name=this.name;if(this.usage!==35044)t.usage=this.usage;return t}dispose(){this.dispatchEvent({type:"dispose"})}}class Nr extends Ie{constructor(t,e,i){super(new Uint16Array(t),e,i)}}class Dr extends Ie{constructor(t,e,i){super(new Uint32Array(t),e,i)}}class ze extends Ie{constructor(t,e,i){super(new Float32Array(t),e,i)}}var tp=new rn,ys=new w,Ua=new w;class Wi{constructor(t=new w,e=-1){this.isSphere=!0,this.center=t,this.radius=e}set(t,e){return this.center.copy(t),this.radius=e,this}setFromPoints(t,e){let i=this.center;if(e!==void 0)i.copy(e);else tp.setFromPoints(t).getCenter(i);let n=0;for(let s=0,r=t.length;s<r;s++)n=Math.max(n,i.distanceToSquared(t[s]));return this.radius=Math.sqrt(n),this}copy(t){return this.center.copy(t.center),this.radius=t.radius,this}isEmpty(){return this.radius<0}makeEmpty(){return this.center.set(0,0,0),this.radius=-1,this}containsPoint(t){return t.distanceToSquared(this.center)<=this.radius*this.radius}distanceToPoint(t){return t.distanceTo(this.center)-this.radius}intersectsSphere(t){let e=this.radius+t.radius;return t.center.distanceToSquared(this.center)<=e*e}intersectsBox(t){return t.intersectsSphere(this)}intersectsPlane(t){return Math.abs(t.distanceToPoint(this.center))<=this.radius}clampPoint(t,e){let i=this.center.distanceToSquared(t);if(e.copy(t),i>this.radius*this.radius)e.sub(this.center).normalize(),e.multiplyScalar(this.radius).add(this.center);return e}getBoundingBox(t){if(this.isEmpty())return t.makeEmpty(),t;return t.set(this.center,this.center),t.expandByScalar(this.radius),t}applyMatrix4(t){return this.center.applyMatrix4(t),this.radius=this.radius*t.getMaxScaleOnAxis(),this}translate(t){return this.center.add(t),this}expandByPoint(t){if(this.isEmpty())return this.center.copy(t),this.radius=0,this;ys.subVectors(t,this.center);let e=ys.lengthSq();if(e>this.radius*this.radius){let i=Math.sqrt(e),n=(i-this.radius)*0.5;this.center.addScaledVector(ys,n/i),this.radius+=n}return this}union(t){if(t.isEmpty())return this;if(this.isEmpty())return this.copy(t),this;if(this.center.equals(t.center)===!0)this.radius=Math.max(this.radius,t.radius);else Ua.subVectors(t.center,this.center).setLength(t.radius),this.expandByPoint(ys.copy(t.center).add(Ua)),this.expandByPoint(ys.copy(t.center).sub(Ua));return this}equals(t){return t.center.equals(this.center)&&t.radius===this.radius}clone(){return new this.constructor().copy(this)}toJSON(){return{radius:this.radius,center:this.center.toArray()}}fromJSON(t){return this.radius=t.radius,this.center.fromArray(t.center),this}}var ep=0,ui=new Ut,Fa=new $e,Xn=new w,oi=new rn,vs=new rn,Fe=new w;class Qe extends Vi{constructor(){super();this.isBufferGeometry=!0,Object.defineProperty(this,"id",{value:ep++}),this.uuid=es(),this.name="",this.type="BufferGeometry",this.index=null,this.indirect=null,this.indirectOffset=0,this.attributes={},this.morphAttributes={},this.morphTargetsRelative=!1,this.groups=[],this.boundingBox=null,this.boundingSphere=null,this.drawRange={start:0,count:1/0},this.userData={},this._transformed=!1}getIndex(){return this.index}setIndex(t){if(Array.isArray(t))this.index=new((kf(t))?Dr:Nr)(t,1);else this.index=t;return this}setIndirect(t,e=0){return this.indirect=t,this.indirectOffset=e,this}getIndirect(){return this.indirect}getAttribute(t){return this.attributes[t]}setAttribute(t,e){return this.attributes[t]=e,this}deleteAttribute(t){return delete this.attributes[t],this}hasAttribute(t){return this.attributes[t]!==void 0}addGroup(t,e,i=0){this.groups.push({start:t,count:e,materialIndex:i})}clearGroups(){this.groups=[]}setDrawRange(t,e){this.drawRange.start=t,this.drawRange.count=e}applyMatrix4(t){let e=this.attributes.position;if(e!==void 0)e.applyMatrix4(t),e.needsUpdate=!0;let i=this.attributes.normal;if(i!==void 0){let s=new Ot().getNormalMatrix(t);i.applyNormalMatrix(s),i.needsUpdate=!0}let n=this.attributes.tangent;if(n!==void 0)n.transformDirection(t),n.needsUpdate=!0;if(this.boundingBox!==null)this.computeBoundingBox();if(this.boundingSphere!==null)this.computeBoundingSphere();return this._transformed=!0,this}applyQuaternion(t){return ui.makeRotationFromQuaternion(t),this.applyMatrix4(ui),this}rotateX(t){return ui.makeRotationX(t),this.applyMatrix4(ui),this}rotateY(t){return ui.makeRotationY(t),this.applyMatrix4(ui),this}rotateZ(t){return ui.makeRotationZ(t),this.applyMatrix4(ui),this}translate(t,e,i){return ui.makeTranslation(t,e,i),this.applyMatrix4(ui),this}scale(t,e,i){return ui.makeScale(t,e,i),this.applyMatrix4(ui),this}lookAt(t){return Fa.lookAt(t),Fa.updateMatrix(),this.applyMatrix4(Fa.matrix),this}center(){return this.computeBoundingBox(),this.boundingBox.getCenter(Xn).negate(),this.translate(Xn.x,Xn.y,Xn.z),this}setFromPoints(t){let e=this.getAttribute("position");if(e===void 0){let i=[];for(let n=0,s=t.length;n<s;n++){let r=t[n];i.push(r.x,r.y,r.z||0)}this.setAttribute("position",new ze(i,3))}else{let i=Math.min(t.length,e.count);for(let n=0;n<i;n++){let s=t[n];e.setXYZ(n,s.x,s.y,s.z||0)}if(t.length>e.count)Pt("BufferGeometry: Buffer size too small for points data. Use .dispose() and create a new geometry.");e.needsUpdate=!0}return this}computeBoundingBox(){if(this.boundingBox===null)this.boundingBox=new rn;let t=this.attributes.position,e=this.morphAttributes.position;if(t&&t.isGLBufferAttribute){Dt("BufferGeometry.computeBoundingBox(): GLBufferAttribute requires a manual bounding box.",this),this.boundingBox.set(new w(-1/0,-1/0,-1/0),new w(1/0,1/0,1/0));return}if(t!==void 0){if(this.boundingBox.setFromBufferAttribute(t),e)for(let i=0,n=e.length;i<n;i++){let s=e[i];if(oi.setFromBufferAttribute(s),this.morphTargetsRelative)Fe.addVectors(this.boundingBox.min,oi.min),this.boundingBox.expandByPoint(Fe),Fe.addVectors(this.boundingBox.max,oi.max),this.boundingBox.expandByPoint(Fe);else this.boundingBox.expandByPoint(oi.min),this.boundingBox.expandByPoint(oi.max)}}else this.boundingBox.makeEmpty();if(isNaN(this.boundingBox.min.x)||isNaN(this.boundingBox.min.y)||isNaN(this.boundingBox.min.z))Dt('BufferGeometry.computeBoundingBox(): Computed min/max have NaN values. The "position" attribute is likely to have NaN values.',this)}computeBoundingSphere(){if(this.boundingSphere===null)this.boundingSphere=new Wi;let t=this.attributes.position,e=this.morphAttributes.position;if(t&&t.isGLBufferAttribute){Dt("BufferGeometry.computeBoundingSphere(): GLBufferAttribute requires a manual bounding sphere.",this),this.boundingSphere.set(new w,1/0);return}if(t){let i=this.boundingSphere.center;if(oi.setFromBufferAttribute(t),e)for(let s=0,r=e.length;s<r;s++){let a=e[s];if(vs.setFromBufferAttribute(a),this.morphTargetsRelative)Fe.addVectors(oi.min,vs.min),oi.expandByPoint(Fe),Fe.addVectors(oi.max,vs.max),oi.expandByPoint(Fe);else oi.expandByPoint(vs.min),oi.expandByPoint(vs.max)}oi.getCenter(i);let n=0;for(let s=0,r=t.count;s<r;s++)Fe.fromBufferAttribute(t,s),n=Math.max(n,i.distanceToSquared(Fe));if(e)for(let s=0,r=e.length;s<r;s++){let a=e[s],o=this.morphTargetsRelative;for(let l=0,h=a.count;l<h;l++){if(Fe.fromBufferAttribute(a,l),o)Xn.fromBufferAttribute(t,l),Fe.add(Xn);n=Math.max(n,i.distanceToSquared(Fe))}}if(this.boundingSphere.radius=Math.sqrt(n),isNaN(this.boundingSphere.radius))Dt('BufferGeometry.computeBoundingSphere(): Computed radius is NaN. The "position" attribute is likely to have NaN values.',this)}}computeTangents(){let t=this.index,e=this.attributes;if(t===null||e.position===void 0||e.normal===void 0||e.uv===void 0){Dt("BufferGeometry: .computeTangents() failed. Missing required attributes (index, position, normal or uv)");return}let{position:i,normal:n,uv:s}=e,r=this.getAttribute("tangent");if(r===void 0||r.count!==i.count)r=new Ie(new Float32Array(4*i.count),4),this.setAttribute("tangent",r);let a=[],o=[];for(let P=0;P<i.count;P++)a[P]=new w,o[P]=new w;let l=new w,h=new w,u=new w,d=new Ft,c=new Ft,p=new Ft,y=new w,M=new w;function m(P,x,S){l.fromBufferAttribute(i,P),h.fromBufferAttribute(i,x),u.fromBufferAttribute(i,S),d.fromBufferAttribute(s,P),c.fromBufferAttribute(s,x),p.fromBufferAttribute(s,S),h.sub(l),u.sub(l),c.sub(d),p.sub(d);let V=1/(c.x*p.y-p.x*c.y);if(!isFinite(V))return;y.copy(h).multiplyScalar(p.y).addScaledVector(u,-c.y).multiplyScalar(V),M.copy(u).multiplyScalar(c.x).addScaledVector(h,-p.x).multiplyScalar(V),a[P].add(y),a[x].add(y),a[S].add(y),o[P].add(M),o[x].add(M),o[S].add(M)}let f=this.groups;if(f.length===0)f=[{start:0,count:t.count}];for(let P=0,x=f.length;P<x;++P){let S=f[P],{start:V,count:C}=S;for(let G=V,J=V+C;G<J;G+=3)m(t.getX(G+0),t.getX(G+1),t.getX(G+2))}let R=new w,A=new w,b=new w,E=new w;function T(P){b.fromBufferAttribute(n,P),E.copy(b);let x=a[P];R.copy(x),R.sub(b.multiplyScalar(b.dot(x))).normalize(),A.crossVectors(E,x);let V=A.dot(o[P])<0?-1:1;r.setXYZW(P,R.x,R.y,R.z,V)}for(let P=0,x=f.length;P<x;++P){let S=f[P],{start:V,count:C}=S;for(let G=V,J=V+C;G<J;G+=3)T(t.getX(G+0)),T(t.getX(G+1)),T(t.getX(G+2))}this._transformed=!0}computeVertexNormals(){let t=this.index,e=this.getAttribute("position");if(e!==void 0){let i=this.getAttribute("normal");if(i===void 0||i.count!==e.count)i=new Ie(new Float32Array(e.count*3),3),this.setAttribute("normal",i);else for(let d=0,c=i.count;d<c;d++)i.setXYZ(d,0,0,0);let n=new w,s=new w,r=new w,a=new w,o=new w,l=new w,h=new w,u=new w;if(t)for(let d=0,c=t.count;d<c;d+=3){let p=t.getX(d+0),y=t.getX(d+1),M=t.getX(d+2);n.fromBufferAttribute(e,p),s.fromBufferAttribute(e,y),r.fromBufferAttribute(e,M),h.subVectors(r,s),u.subVectors(n,s),h.cross(u),a.fromBufferAttribute(i,p),o.fromBufferAttribute(i,y),l.fromBufferAttribute(i,M),a.add(h),o.add(h),l.add(h),i.setXYZ(p,a.x,a.y,a.z),i.setXYZ(y,o.x,o.y,o.z),i.setXYZ(M,l.x,l.y,l.z)}else for(let d=0,c=e.count;d<c;d+=3)n.fromBufferAttribute(e,d+0),s.fromBufferAttribute(e,d+1),r.fromBufferAttribute(e,d+2),h.subVectors(r,s),u.subVectors(n,s),h.cross(u),i.setXYZ(d+0,h.x,h.y,h.z),i.setXYZ(d+1,h.x,h.y,h.z),i.setXYZ(d+2,h.x,h.y,h.z);this.normalizeNormals(),i.needsUpdate=!0}}normalizeNormals(){let t=this.attributes.normal;for(let e=0,i=t.count;e<i;e++)Fe.fromBufferAttribute(t,e),Fe.normalize(),t.setXYZ(e,Fe.x,Fe.y,Fe.z)}toNonIndexed(){function t(a,o){let{array:l,itemSize:h,normalized:u}=a,d=new l.constructor(o.length*h),c=0,p=0;for(let y=0,M=o.length;y<M;y++){if(a.isInterleavedBufferAttribute)c=o[y]*a.data.stride+a.offset;else c=o[y]*h;for(let m=0;m<h;m++)d[p++]=l[c++]}return new Ie(d,h,u)}if(this.index===null)return Pt("BufferGeometry.toNonIndexed(): BufferGeometry is already non-indexed."),this;let e=new Qe,i=this.index.array,n=this.attributes;for(let a in n){let o=n[a],l=t(o,i);e.setAttribute(a,l)}let s=this.morphAttributes;for(let a in s){let o=[],l=s[a];for(let h=0,u=l.length;h<u;h++){let d=l[h],c=t(d,i);o.push(c)}e.morphAttributes[a]=o}e.morphTargetsRelative=this.morphTargetsRelative;let r=this.groups;for(let a=0,o=r.length;a<o;a++){let l=r[a];e.addGroup(l.start,l.count,l.materialIndex)}return e}toJSON(){let t={metadata:{version:4.7,type:"BufferGeometry",generator:"BufferGeometry.toJSON"}};if(t.uuid=this.uuid,t.type=this.parameters!==void 0&&this._transformed===!0?"BufferGeometry":this.type,this.name!=="")t.name=this.name;if(Object.keys(this.userData).length>0)t.userData=this.userData;if(this.parameters!==void 0&&this._transformed!==!0){let o=this.parameters;for(let l in o)if(o[l]!==void 0)t[l]=o[l];return t}t.data={attributes:{}};let e=this.index;if(e!==null)t.data.index={type:e.array.constructor.name,array:Array.prototype.slice.call(e.array)};let i=this.attributes;for(let o in i){let l=i[o];t.data.attributes[o]=l.toJSON(t.data)}let n={},s=!1;for(let o in this.morphAttributes){let l=this.morphAttributes[o],h=[];for(let u=0,d=l.length;u<d;u++){let c=l[u];h.push(c.toJSON(t.data))}if(h.length>0)n[o]=h,s=!0}if(s)t.data.morphAttributes=n,t.data.morphTargetsRelative=this.morphTargetsRelative;let r=this.groups;if(r.length>0)t.data.groups=JSON.parse(JSON.stringify(r));let a=this.boundingSphere;if(a!==null)t.data.boundingSphere=a.toJSON();return t}clone(){return new this.constructor().copy(this)}copy(t){this.index=null,this.attributes={},this.morphAttributes={},this.groups=[],this.boundingBox=null,this.boundingSphere=null;let e={};this.name=t.name;let i=t.index;if(i!==null)this.setIndex(i.clone());let n=t.attributes;for(let l in n){let h=n[l];this.setAttribute(l,h.clone(e))}let s=t.morphAttributes;for(let l in s){let h=[],u=s[l];for(let d=0,c=u.length;d<c;d++)h.push(u[d].clone(e));this.morphAttributes[l]=h}this.morphTargetsRelative=t.morphTargetsRelative;let r=t.groups;for(let l=0,h=r.length;l<h;l++){let u=r[l];this.addGroup(u.start,u.count,u.materialIndex)}let a=t.boundingBox;if(a!==null)this.boundingBox=a.clone();let o=t.boundingSphere;if(o!==null)this.boundingSphere=o.clone();return this.drawRange.start=t.drawRange.start,this.drawRange.count=t.drawRange.count,this.userData=t.userData,this._transformed=t._transformed,this}dispose(){this.dispatchEvent({type:"dispose"})}}var ip=0;class is extends Vi{constructor(){super();this.isMaterial=!0,Object.defineProperty(this,"id",{value:ip++}),this.uuid=es(),this.name="",this.type="Material",this.blending=1,this.side=0,this.vertexColors=!1,this.opacity=1,this.transparent=!1,this.alphaHash=!1,this.blendSrc=204,this.blendDst=205,this.blendEquation=100,this.blendSrcAlpha=null,this.blendDstAlpha=null,this.blendEquationAlpha=null,this.blendColor=new Gt(0,0,0),this.blendAlpha=0,this.depthFunc=3,this.depthTest=!0,this.depthWrite=!0,this.stencilWriteMask=255,this.stencilFunc=519,this.stencilRef=0,this.stencilFuncMask=255,this.stencilFail=7680,this.stencilZFail=7680,this.stencilZPass=7680,this.stencilWrite=!1,this.clippingPlanes=null,this.clipIntersection=!1,this.clipShadows=!1,this.shadowSide=null,this.colorWrite=!0,this.precision=null,this.polygonOffset=!1,this.polygonOffsetFactor=0,this.polygonOffsetUnits=0,this.dithering=!1,this.alphaToCoverage=!1,this.premultipliedAlpha=!1,this.forceSinglePass=!1,this.allowOverride=!0,this.visible=!0,this.toneMapped=!0,this.userData={},this.version=0,this._alphaTest=0}get alphaTest(){return this._alphaTest}set alphaTest(t){if(this._alphaTest>0!==t>0)this.version++;this._alphaTest=t}onBeforeRender(){}onBeforeCompile(){}customProgramCacheKey(){return this.onBeforeCompile.toString()}setValues(t){if(t===void 0)return;for(let e in t){let i=t[e];if(i===void 0){Pt(`Material: parameter '${e}' has value of undefined.`);continue}let n=this[e];if(n===void 0){Pt(`Material: '${e}' is not a property of THREE.${this.type}.`);continue}if(n&&n.isColor)n.set(i);else if(n&&n.isVector2&&(i&&i.isVector2)||n&&n.isEuler&&(i&&i.isEuler)||n&&n.isVector3&&(i&&i.isVector3))n.copy(i);else this[e]=i}}toJSON(t){let e=t===void 0||typeof t==="string";if(e)t={textures:{},images:{}};let i={metadata:{version:4.7,type:"Material",generator:"Material.toJSON"}};if(i.uuid=this.uuid,i.type=this.type,this.name!=="")i.name=this.name;if(this.color&&this.color.isColor)i.color=this.color.getHex();if(this.roughness!==void 0)i.roughness=this.roughness;if(this.metalness!==void 0)i.metalness=this.metalness;if(this.sheen!==void 0)i.sheen=this.sheen;if(this.sheenColor&&this.sheenColor.isColor)i.sheenColor=this.sheenColor.getHex();if(this.sheenRoughness!==void 0)i.sheenRoughness=this.sheenRoughness;if(this.emissive&&this.emissive.isColor)i.emissive=this.emissive.getHex();if(this.emissiveIntensity!==void 0&&this.emissiveIntensity!==1)i.emissiveIntensity=this.emissiveIntensity;if(this.specular&&this.specular.isColor)i.specular=this.specular.getHex();if(this.specularIntensity!==void 0)i.specularIntensity=this.specularIntensity;if(this.specularColor&&this.specularColor.isColor)i.specularColor=this.specularColor.getHex();if(this.shininess!==void 0)i.shininess=this.shininess;if(this.clearcoat!==void 0)i.clearcoat=this.clearcoat;if(this.clearcoatRoughness!==void 0)i.clearcoatRoughness=this.clearcoatRoughness;if(this.clearcoatMap&&this.clearcoatMap.isTexture)i.clearcoatMap=this.clearcoatMap.toJSON(t).uuid;if(this.clearcoatRoughnessMap&&this.clearcoatRoughnessMap.isTexture)i.clearcoatRoughnessMap=this.clearcoatRoughnessMap.toJSON(t).uuid;if(this.clearcoatNormalMap&&this.clearcoatNormalMap.isTexture)i.clearcoatNormalMap=this.clearcoatNormalMap.toJSON(t).uuid,i.clearcoatNormalScale=this.clearcoatNormalScale.toArray();if(this.sheenColorMap&&this.sheenColorMap.isTexture)i.sheenColorMap=this.sheenColorMap.toJSON(t).uuid;if(this.sheenRoughnessMap&&this.sheenRoughnessMap.isTexture)i.sheenRoughnessMap=this.sheenRoughnessMap.toJSON(t).uuid;if(this.dispersion!==void 0)i.dispersion=this.dispersion;if(this.iridescence!==void 0)i.iridescence=this.iridescence;if(this.iridescenceIOR!==void 0)i.iridescenceIOR=this.iridescenceIOR;if(this.iridescenceThicknessRange!==void 0)i.iridescenceThicknessRange=this.iridescenceThicknessRange;if(this.iridescenceMap&&this.iridescenceMap.isTexture)i.iridescenceMap=this.iridescenceMap.toJSON(t).uuid;if(this.iridescenceThicknessMap&&this.iridescenceThicknessMap.isTexture)i.iridescenceThicknessMap=this.iridescenceThicknessMap.toJSON(t).uuid;if(this.anisotropy!==void 0)i.anisotropy=this.anisotropy;if(this.anisotropyRotation!==void 0)i.anisotropyRotation=this.anisotropyRotation;if(this.anisotropyMap&&this.anisotropyMap.isTexture)i.anisotropyMap=this.anisotropyMap.toJSON(t).uuid;if(this.map&&this.map.isTexture)i.map=this.map.toJSON(t).uuid;if(this.matcap&&this.matcap.isTexture)i.matcap=this.matcap.toJSON(t).uuid;if(this.alphaMap&&this.alphaMap.isTexture)i.alphaMap=this.alphaMap.toJSON(t).uuid;if(this.lightMap&&this.lightMap.isTexture)i.lightMap=this.lightMap.toJSON(t).uuid,i.lightMapIntensity=this.lightMapIntensity;if(this.aoMap&&this.aoMap.isTexture)i.aoMap=this.aoMap.toJSON(t).uuid,i.aoMapIntensity=this.aoMapIntensity;if(this.bumpMap&&this.bumpMap.isTexture)i.bumpMap=this.bumpMap.toJSON(t).uuid,i.bumpScale=this.bumpScale;if(this.normalMap&&this.normalMap.isTexture)i.normalMap=this.normalMap.toJSON(t).uuid,i.normalMapType=this.normalMapType,i.normalScale=this.normalScale.toArray();if(this.displacementMap&&this.displacementMap.isTexture)i.displacementMap=this.displacementMap.toJSON(t).uuid,i.displacementScale=this.displacementScale,i.displacementBias=this.displacementBias;if(this.roughnessMap&&this.roughnessMap.isTexture)i.roughnessMap=this.roughnessMap.toJSON(t).uuid;if(this.metalnessMap&&this.metalnessMap.isTexture)i.metalnessMap=this.metalnessMap.toJSON(t).uuid;if(this.emissiveMap&&this.emissiveMap.isTexture)i.emissiveMap=this.emissiveMap.toJSON(t).uuid;if(this.specularMap&&this.specularMap.isTexture)i.specularMap=this.specularMap.toJSON(t).uuid;if(this.specularIntensityMap&&this.specularIntensityMap.isTexture)i.specularIntensityMap=this.specularIntensityMap.toJSON(t).uuid;if(this.specularColorMap&&this.specularColorMap.isTexture)i.specularColorMap=this.specularColorMap.toJSON(t).uuid;if(this.envMap&&this.envMap.isTexture){if(i.envMap=this.envMap.toJSON(t).uuid,this.combine!==void 0)i.combine=this.combine}if(this.envMapRotation!==void 0)i.envMapRotation=this.envMapRotation.toArray();if(this.envMapIntensity!==void 0)i.envMapIntensity=this.envMapIntensity;if(this.reflectivity!==void 0)i.reflectivity=this.reflectivity;if(this.refractionRatio!==void 0)i.refractionRatio=this.refractionRatio;if(this.gradientMap&&this.gradientMap.isTexture)i.gradientMap=this.gradientMap.toJSON(t).uuid;if(this.transmission!==void 0)i.transmission=this.transmission;if(this.transmissionMap&&this.transmissionMap.isTexture)i.transmissionMap=this.transmissionMap.toJSON(t).uuid;if(this.thickness!==void 0)i.thickness=this.thickness;if(this.thicknessMap&&this.thicknessMap.isTexture)i.thicknessMap=this.thicknessMap.toJSON(t).uuid;if(this.attenuationDistance!==void 0&&this.attenuationDistance!==1/0)i.attenuationDistance=this.attenuationDistance;if(this.attenuationColor!==void 0)i.attenuationColor=this.attenuationColor.getHex();if(this.size!==void 0)i.size=this.size;if(this.shadowSide!==null)i.shadowSide=this.shadowSide;if(this.sizeAttenuation!==void 0)i.sizeAttenuation=this.sizeAttenuation;if(this.blending!==1)i.blending=this.blending;if(this.side!==0)i.side=this.side;if(this.vertexColors===!0)i.vertexColors=!0;if(this.opacity<1)i.opacity=this.opacity;if(this.transparent===!0)i.transparent=!0;if(this.blendSrc!==204)i.blendSrc=this.blendSrc;if(this.blendDst!==205)i.blendDst=this.blendDst;if(this.blendEquation!==100)i.blendEquation=this.blendEquation;if(this.blendSrcAlpha!==null)i.blendSrcAlpha=this.blendSrcAlpha;if(this.blendDstAlpha!==null)i.blendDstAlpha=this.blendDstAlpha;if(this.blendEquationAlpha!==null)i.blendEquationAlpha=this.blendEquationAlpha;if(this.blendColor&&this.blendColor.isColor)i.blendColor=this.blendColor.getHex();if(this.blendAlpha!==0)i.blendAlpha=this.blendAlpha;if(this.depthFunc!==3)i.depthFunc=this.depthFunc;if(this.depthTest===!1)i.depthTest=this.depthTest;if(this.depthWrite===!1)i.depthWrite=this.depthWrite;if(this.colorWrite===!1)i.colorWrite=this.colorWrite;if(this.stencilWriteMask!==255)i.stencilWriteMask=this.stencilWriteMask;if(this.stencilFunc!==519)i.stencilFunc=this.stencilFunc;if(this.stencilRef!==0)i.stencilRef=this.stencilRef;if(this.stencilFuncMask!==255)i.stencilFuncMask=this.stencilFuncMask;if(this.stencilFail!==7680)i.stencilFail=this.stencilFail;if(this.stencilZFail!==7680)i.stencilZFail=this.stencilZFail;if(this.stencilZPass!==7680)i.stencilZPass=this.stencilZPass;if(this.stencilWrite===!0)i.stencilWrite=this.stencilWrite;if(this.rotation!==void 0&&this.rotation!==0)i.rotation=this.rotation;if(this.polygonOffset===!0)i.polygonOffset=!0;if(this.polygonOffsetFactor!==0)i.polygonOffsetFactor=this.polygonOffsetFactor;if(this.polygonOffsetUnits!==0)i.polygonOffsetUnits=this.polygonOffsetUnits;if(this.linewidth!==void 0&&this.linewidth!==1)i.linewidth=this.linewidth;if(this.dashSize!==void 0)i.dashSize=this.dashSize;if(this.gapSize!==void 0)i.gapSize=this.gapSize;if(this.scale!==void 0)i.scale=this.scale;if(this.dithering===!0)i.dithering=!0;if(this.alphaTest>0)i.alphaTest=this.alphaTest;if(this.alphaHash===!0)i.alphaHash=!0;if(this.alphaToCoverage===!0)i.alphaToCoverage=!0;if(this.premultipliedAlpha===!0)i.premultipliedAlpha=!0;if(this.forceSinglePass===!0)i.forceSinglePass=!0;if(this.allowOverride===!1)i.allowOverride=!1;if(this.wireframe===!0)i.wireframe=!0;if(this.wireframeLinewidth>1)i.wireframeLinewidth=this.wireframeLinewidth;if(this.wireframeLinecap!=="round")i.wireframeLinecap=this.wireframeLinecap;if(this.wireframeLinejoin!=="round")i.wireframeLinejoin=this.wireframeLinejoin;if(this.flatShading===!0)i.flatShading=!0;if(this.visible===!1)i.visible=!1;if(this.toneMapped===!1)i.toneMapped=!1;if(this.fog===!1)i.fog=!1;if(Object.keys(this.userData).length>0)i.userData=this.userData;function n(s){let r=[];for(let a in s){let o=s[a];delete o.metadata,r.push(o)}return r}if(e){let s=n(t.textures),r=n(t.images);if(s.length>0)i.textures=s;if(r.length>0)i.images=r}return i}fromJSON(t,e){if(t.uuid!==void 0)this.uuid=t.uuid;if(t.name!==void 0)this.name=t.name;if(t.color!==void 0&&this.color!==void 0)this.color.setHex(t.color);if(t.roughness!==void 0)this.roughness=t.roughness;if(t.metalness!==void 0)this.metalness=t.metalness;if(t.sheen!==void 0)this.sheen=t.sheen;if(t.sheenColor!==void 0)this.sheenColor=new Gt().setHex(t.sheenColor);if(t.sheenRoughness!==void 0)this.sheenRoughness=t.sheenRoughness;if(t.emissive!==void 0&&this.emissive!==void 0)this.emissive.setHex(t.emissive);if(t.specular!==void 0&&this.specular!==void 0)this.specular.setHex(t.specular);if(t.specularIntensity!==void 0)this.specularIntensity=t.specularIntensity;if(t.specularColor!==void 0&&this.specularColor!==void 0)this.specularColor.setHex(t.specularColor);if(t.shininess!==void 0)this.shininess=t.shininess;if(t.clearcoat!==void 0)this.clearcoat=t.clearcoat;if(t.clearcoatRoughness!==void 0)this.clearcoatRoughness=t.clearcoatRoughness;if(t.dispersion!==void 0)this.dispersion=t.dispersion;if(t.iridescence!==void 0)this.iridescence=t.iridescence;if(t.iridescenceIOR!==void 0)this.iridescenceIOR=t.iridescenceIOR;if(t.iridescenceThicknessRange!==void 0)this.iridescenceThicknessRange=t.iridescenceThicknessRange;if(t.transmission!==void 0)this.transmission=t.transmission;if(t.thickness!==void 0)this.thickness=t.thickness;if(t.attenuationDistance!==void 0)this.attenuationDistance=t.attenuationDistance;if(t.attenuationColor!==void 0&&this.attenuationColor!==void 0)this.attenuationColor.setHex(t.attenuationColor);if(t.anisotropy!==void 0)this.anisotropy=t.anisotropy;if(t.anisotropyRotation!==void 0)this.anisotropyRotation=t.anisotropyRotation;if(t.fog!==void 0)this.fog=t.fog;if(t.flatShading!==void 0)this.flatShading=t.flatShading;if(t.blending!==void 0)this.blending=t.blending;if(t.combine!==void 0)this.combine=t.combine;if(t.side!==void 0)this.side=t.side;if(t.shadowSide!==void 0)this.shadowSide=t.shadowSide;if(t.opacity!==void 0)this.opacity=t.opacity;if(t.transparent!==void 0)this.transparent=t.transparent;if(t.alphaTest!==void 0)this.alphaTest=t.alphaTest;if(t.alphaHash!==void 0)this.alphaHash=t.alphaHash;if(t.depthFunc!==void 0)this.depthFunc=t.depthFunc;if(t.depthTest!==void 0)this.depthTest=t.depthTest;if(t.depthWrite!==void 0)this.depthWrite=t.depthWrite;if(t.colorWrite!==void 0)this.colorWrite=t.colorWrite;if(t.blendSrc!==void 0)this.blendSrc=t.blendSrc;if(t.blendDst!==void 0)this.blendDst=t.blendDst;if(t.blendEquation!==void 0)this.blendEquation=t.blendEquation;if(t.blendSrcAlpha!==void 0)this.blendSrcAlpha=t.blendSrcAlpha;if(t.blendDstAlpha!==void 0)this.blendDstAlpha=t.blendDstAlpha;if(t.blendEquationAlpha!==void 0)this.blendEquationAlpha=t.blendEquationAlpha;if(t.blendColor!==void 0&&this.blendColor!==void 0)this.blendColor.setHex(t.blendColor);if(t.blendAlpha!==void 0)this.blendAlpha=t.blendAlpha;if(t.stencilWriteMask!==void 0)this.stencilWriteMask=t.stencilWriteMask;if(t.stencilFunc!==void 0)this.stencilFunc=t.stencilFunc;if(t.stencilRef!==void 0)this.stencilRef=t.stencilRef;if(t.stencilFuncMask!==void 0)this.stencilFuncMask=t.stencilFuncMask;if(t.stencilFail!==void 0)this.stencilFail=t.stencilFail;if(t.stencilZFail!==void 0)this.stencilZFail=t.stencilZFail;if(t.stencilZPass!==void 0)this.stencilZPass=t.stencilZPass;if(t.stencilWrite!==void 0)this.stencilWrite=t.stencilWrite;if(t.wireframe!==void 0)this.wireframe=t.wireframe;if(t.wireframeLinewidth!==void 0)this.wireframeLinewidth=t.wireframeLinewidth;if(t.wireframeLinecap!==void 0)this.wireframeLinecap=t.wireframeLinecap;if(t.wireframeLinejoin!==void 0)this.wireframeLinejoin=t.wireframeLinejoin;if(t.rotation!==void 0)this.rotation=t.rotation;if(t.linewidth!==void 0)this.linewidth=t.linewidth;if(t.dashSize!==void 0)this.dashSize=t.dashSize;if(t.gapSize!==void 0)this.gapSize=t.gapSize;if(t.scale!==void 0)this.scale=t.scale;if(t.polygonOffset!==void 0)this.polygonOffset=t.polygonOffset;if(t.polygonOffsetFactor!==void 0)this.polygonOffsetFactor=t.polygonOffsetFactor;if(t.polygonOffsetUnits!==void 0)this.polygonOffsetUnits=t.polygonOffsetUnits;if(t.dithering!==void 0)this.dithering=t.dithering;if(t.alphaToCoverage!==void 0)this.alphaToCoverage=t.alphaToCoverage;if(t.premultipliedAlpha!==void 0)this.premultipliedAlpha=t.premultipliedAlpha;if(t.forceSinglePass!==void 0)this.forceSinglePass=t.forceSinglePass;if(t.allowOverride!==void 0)this.allowOverride=t.allowOverride;if(t.visible!==void 0)this.visible=t.visible;if(t.toneMapped!==void 0)this.toneMapped=t.toneMapped;if(t.userData!==void 0)this.userData=t.userData;if(t.vertexColors!==void 0)if(typeof t.vertexColors==="number")this.vertexColors=t.vertexColors>0;else this.vertexColors=t.vertexColors;if(t.size!==void 0)this.size=t.size;if(t.sizeAttenuation!==void 0)this.sizeAttenuation=t.sizeAttenuation;if(t.map!==void 0)this.map=e[t.map]||null;if(t.matcap!==void 0)this.matcap=e[t.matcap]||null;if(t.alphaMap!==void 0)this.alphaMap=e[t.alphaMap]||null;if(t.bumpMap!==void 0)this.bumpMap=e[t.bumpMap]||null;if(t.bumpScale!==void 0)this.bumpScale=t.bumpScale;if(t.normalMap!==void 0)this.normalMap=e[t.normalMap]||null;if(t.normalMapType!==void 0)this.normalMapType=t.normalMapType;if(t.normalScale!==void 0){let i=t.normalScale;if(Array.isArray(i)===!1)i=[i,i];this.normalScale=new Ft().fromArray(i)}if(t.displacementMap!==void 0)this.displacementMap=e[t.displacementMap]||null;if(t.displacementScale!==void 0)this.displacementScale=t.displacementScale;if(t.displacementBias!==void 0)this.displacementBias=t.displacementBias;if(t.roughnessMap!==void 0)this.roughnessMap=e[t.roughnessMap]||null;if(t.metalnessMap!==void 0)this.metalnessMap=e[t.metalnessMap]||null;if(t.emissiveMap!==void 0)this.emissiveMap=e[t.emissiveMap]||null;if(t.emissiveIntensity!==void 0)this.emissiveIntensity=t.emissiveIntensity;if(t.specularMap!==void 0)this.specularMap=e[t.specularMap]||null;if(t.specularIntensityMap!==void 0)this.specularIntensityMap=e[t.specularIntensityMap]||null;if(t.specularColorMap!==void 0)this.specularColorMap=e[t.specularColorMap]||null;if(t.envMap!==void 0)this.envMap=e[t.envMap]||null;if(t.envMapRotation!==void 0)this.envMapRotation.fromArray(t.envMapRotation);if(t.envMapIntensity!==void 0)this.envMapIntensity=t.envMapIntensity;if(t.reflectivity!==void 0)this.reflectivity=t.reflectivity;if(t.refractionRatio!==void 0)this.refractionRatio=t.refractionRatio;if(t.lightMap!==void 0)this.lightMap=e[t.lightMap]||null;if(t.lightMapIntensity!==void 0)this.lightMapIntensity=t.lightMapIntensity;if(t.aoMap!==void 0)this.aoMap=e[t.aoMap]||null;if(t.aoMapIntensity!==void 0)this.aoMapIntensity=t.aoMapIntensity;if(t.gradientMap!==void 0)this.gradientMap=e[t.gradientMap]||null;if(t.clearcoatMap!==void 0)this.clearcoatMap=e[t.clearcoatMap]||null;if(t.clearcoatRoughnessMap!==void 0)this.clearcoatRoughnessMap=e[t.clearcoatRoughnessMap]||null;if(t.clearcoatNormalMap!==void 0)this.clearcoatNormalMap=e[t.clearcoatNormalMap]||null;if(t.clearcoatNormalScale!==void 0)this.clearcoatNormalScale=new Ft().fromArray(t.clearcoatNormalScale);if(t.iridescenceMap!==void 0)this.iridescenceMap=e[t.iridescenceMap]||null;if(t.iridescenceThicknessMap!==void 0)this.iridescenceThicknessMap=e[t.iridescenceThicknessMap]||null;if(t.transmissionMap!==void 0)this.transmissionMap=e[t.transmissionMap]||null;if(t.thicknessMap!==void 0)this.thicknessMap=e[t.thicknessMap]||null;if(t.anisotropyMap!==void 0)this.anisotropyMap=e[t.anisotropyMap]||null;if(t.sheenColorMap!==void 0)this.sheenColorMap=e[t.sheenColorMap]||null;if(t.sheenRoughnessMap!==void 0)this.sheenRoughnessMap=e[t.sheenRoughnessMap]||null;return this}clone(){return new this.constructor().copy(this)}copy(t){this.name=t.name,this.blending=t.blending,this.side=t.side,this.vertexColors=t.vertexColors,this.opacity=t.opacity,this.transparent=t.transparent,this.blendSrc=t.blendSrc,this.blendDst=t.blendDst,this.blendEquation=t.blendEquation,this.blendSrcAlpha=t.blendSrcAlpha,this.blendDstAlpha=t.blendDstAlpha,this.blendEquationAlpha=t.blendEquationAlpha,this.blendColor.copy(t.blendColor),this.blendAlpha=t.blendAlpha,this.depthFunc=t.depthFunc,this.depthTest=t.depthTest,this.depthWrite=t.depthWrite,this.stencilWriteMask=t.stencilWriteMask,this.stencilFunc=t.stencilFunc,this.stencilRef=t.stencilRef,this.stencilFuncMask=t.stencilFuncMask,this.stencilFail=t.stencilFail,this.stencilZFail=t.stencilZFail,this.stencilZPass=t.stencilZPass,this.stencilWrite=t.stencilWrite;let e=t.clippingPlanes,i=null;if(e!==null){let n=e.length;i=Array(n);for(let s=0;s!==n;++s)i[s]=e[s].clone()}return this.clippingPlanes=i,this.clipIntersection=t.clipIntersection,this.clipShadows=t.clipShadows,this.shadowSide=t.shadowSide,this.colorWrite=t.colorWrite,this.precision=t.precision,this.polygonOffset=t.polygonOffset,this.polygonOffsetFactor=t.polygonOffsetFactor,this.polygonOffsetUnits=t.polygonOffsetUnits,this.dithering=t.dithering,this.alphaTest=t.alphaTest,this.alphaHash=t.alphaHash,this.alphaToCoverage=t.alphaToCoverage,this.premultipliedAlpha=t.premultipliedAlpha,this.forceSinglePass=t.forceSinglePass,this.allowOverride=t.allowOverride,this.visible=t.visible,this.toneMapped=t.toneMapped,this.userData=JSON.parse(JSON.stringify(t.userData)),this}dispose(){this.dispatchEvent({type:"dispose"})}set needsUpdate(t){if(t===!0)this.version++}}var Bi=new w,Oa=new w,nr=new w,tn=new w,Ba=new w,sr=new w,za=new w;class Ur{constructor(t=new w,e=new w(0,0,-1)){this.origin=t,this.direction=e}set(t,e){return this.origin.copy(t),this.direction.copy(e),this}copy(t){return this.origin.copy(t.origin),this.direction.copy(t.direction),this}at(t,e){return e.copy(this.origin).addScaledVector(this.direction,t)}lookAt(t){return this.direction.copy(t).sub(this.origin).normalize(),this}recast(t){return this.origin.copy(this.at(t,Bi)),this}closestPointToPoint(t,e){e.subVectors(t,this.origin);let i=e.dot(this.direction);if(i<0)return e.copy(this.origin);return e.copy(this.origin).addScaledVector(this.direction,i)}distanceToPoint(t){return Math.sqrt(this.distanceSqToPoint(t))}distanceSqToPoint(t){let e=Bi.subVectors(t,this.origin).dot(this.direction);if(e<0)return this.origin.distanceToSquared(t);return Bi.copy(this.origin).addScaledVector(this.direction,e),Bi.distanceToSquared(t)}distanceSqToSegment(t,e,i,n){Oa.copy(t).add(e).multiplyScalar(0.5),nr.copy(e).sub(t).normalize(),tn.copy(this.origin).sub(Oa);let s=t.distanceTo(e)*0.5,r=-this.direction.dot(nr),a=tn.dot(this.direction),o=-tn.dot(nr),l=tn.lengthSq(),h=Math.abs(1-r*r),u,d,c,p;if(h>0)if(u=r*o-a,d=r*a-o,p=s*h,u>=0)if(d>=-p)if(d<=p){let y=1/h;u*=y,d*=y,c=u*(u+r*d+2*a)+d*(r*u+d+2*o)+l}else d=s,u=Math.max(0,-(r*d+a)),c=-u*u+d*(d+2*o)+l;else d=-s,u=Math.max(0,-(r*d+a)),c=-u*u+d*(d+2*o)+l;else if(d<=-p)u=Math.max(0,-(-r*s+a)),d=u>0?-s:Math.min(Math.max(-s,-o),s),c=-u*u+d*(d+2*o)+l;else if(d<=p)u=0,d=Math.min(Math.max(-s,-o),s),c=d*(d+2*o)+l;else u=Math.max(0,-(r*s+a)),d=u>0?s:Math.min(Math.max(-s,-o),s),c=-u*u+d*(d+2*o)+l;else d=r>0?-s:s,u=Math.max(0,-(r*d+a)),c=-u*u+d*(d+2*o)+l;if(i)i.copy(this.origin).addScaledVector(this.direction,u);if(n)n.copy(Oa).addScaledVector(nr,d);return c}intersectSphere(t,e){Bi.subVectors(t.center,this.origin);let i=Bi.dot(this.direction),n=Bi.dot(Bi)-i*i,s=t.radius*t.radius;if(n>s)return null;let r=Math.sqrt(s-n),a=i-r,o=i+r;if(o<0)return null;if(a<0)return this.at(o,e);return this.at(a,e)}intersectsSphere(t){if(t.radius<0)return!1;return this.distanceSqToPoint(t.center)<=t.radius*t.radius}distanceToPlane(t){let e=t.normal.dot(this.direction);if(e===0){if(t.distanceToPoint(this.origin)===0)return 0;return null}let i=-(this.origin.dot(t.normal)+t.constant)/e;return i>=0?i:null}intersectPlane(t,e){let i=this.distanceToPlane(t);if(i===null)return null;return this.at(i,e)}intersectsPlane(t){let e=t.distanceToPoint(this.origin);if(e===0)return!0;if(t.normal.dot(this.direction)*e<0)return!0;return!1}intersectBox(t,e){let i,n,s,r,a,o,l=1/this.direction.x,h=1/this.direction.y,u=1/this.direction.z,d=this.origin;if(l>=0)i=(t.min.x-d.x)*l,n=(t.max.x-d.x)*l;else i=(t.max.x-d.x)*l,n=(t.min.x-d.x)*l;if(h>=0)s=(t.min.y-d.y)*h,r=(t.max.y-d.y)*h;else s=(t.max.y-d.y)*h,r=(t.min.y-d.y)*h;if(i>r||s>n)return null;if(s>i||isNaN(i))i=s;if(r<n||isNaN(n))n=r;if(u>=0)a=(t.min.z-d.z)*u,o=(t.max.z-d.z)*u;else a=(t.max.z-d.z)*u,o=(t.min.z-d.z)*u;if(i>o||a>n)return null;if(a>i||i!==i)i=a;if(o<n||n!==n)n=o;if(n<0)return null;return this.at(i>=0?i:n,e)}intersectsBox(t){return this.intersectBox(t,Bi)!==null}intersectTriangle(t,e,i,n,s){Ba.subVectors(e,t),sr.subVectors(i,t),za.crossVectors(Ba,sr);let r=this.direction.dot(za),a;if(r>0){if(n)return null;a=1}else if(r<0)a=-1,r=-r;else return null;tn.subVectors(this.origin,t);let o=a*this.direction.dot(sr.crossVectors(tn,sr));if(o<0)return null;let l=a*this.direction.dot(Ba.cross(tn));if(l<0)return null;if(o+l>r)return null;let h=-a*tn.dot(za);if(h<0)return null;return this.at(h/r,s)}applyMatrix4(t){return this.origin.applyMatrix4(t),this.direction.transformDirection(t),this}equals(t){return t.origin.equals(this.origin)&&t.direction.equals(this.direction)}clone(){return new this.constructor().copy(this)}}class Fr extends is{constructor(t){super();this.isMeshBasicMaterial=!0,this.type="MeshBasicMaterial",this.color=new Gt(16777215),this.map=null,this.lightMap=null,this.lightMapIntensity=1,this.aoMap=null,this.aoMapIntensity=1,this.specularMap=null,this.alphaMap=null,this.envMap=null,this.envMapRotation=new Xe,this.combine=0,this.reflectivity=1,this.refractionRatio=0.98,this.wireframe=!1,this.wireframeLinewidth=1,this.wireframeLinecap="round",this.wireframeLinejoin="round",this.fog=!0,this.setValues(t)}copy(t){return super.copy(t),this.color.copy(t.color),this.map=t.map,this.lightMap=t.lightMap,this.lightMapIntensity=t.lightMapIntensity,this.aoMap=t.aoMap,this.aoMapIntensity=t.aoMapIntensity,this.specularMap=t.specularMap,this.alphaMap=t.alphaMap,this.envMap=t.envMap,this.envMapRotation.copy(t.envMapRotation),this.combine=t.combine,this.reflectivity=t.reflectivity,this.refractionRatio=t.refractionRatio,this.wireframe=t.wireframe,this.wireframeLinewidth=t.wireframeLinewidth,this.wireframeLinecap=t.wireframeLinecap,this.wireframeLinejoin=t.wireframeLinejoin,this.fog=t.fog,this}}var rc=new Ut,xn=new Ur,rr=new Wi,ac=new w,ar=new w,or=new w,lr=new w,ka=new w,hr=new w,oc=new w,cr=new w;class Ae extends $e{constructor(t=new Qe,e=new Fr){super();this.isMesh=!0,this.type="Mesh",this.geometry=t,this.material=e,this.morphTargetDictionary=void 0,this.morphTargetInfluences=void 0,this.count=1,this.updateMorphTargets()}copy(t,e){if(super.copy(t,e),t.morphTargetInfluences!==void 0)this.morphTargetInfluences=t.morphTargetInfluences.slice();if(t.morphTargetDictionary!==void 0)this.morphTargetDictionary=Object.assign({},t.morphTargetDictionary);return this.material=Array.isArray(t.material)?t.material.slice():t.material,this.geometry=t.geometry,this}updateMorphTargets(){let e=this.geometry.morphAttributes,i=Object.keys(e);if(i.length>0){let n=e[i[0]];if(n!==void 0){this.morphTargetInfluences=[],this.morphTargetDictionary={};for(let s=0,r=n.length;s<r;s++){let a=n[s].name||String(s);this.morphTargetInfluences.push(0),this.morphTargetDictionary[a]=s}}}}getVertexPosition(t,e){let i=this.geometry,n=i.attributes.position,s=i.morphAttributes.position,r=i.morphTargetsRelative;e.fromBufferAttribute(n,t);let a=this.morphTargetInfluences;if(s&&a){hr.set(0,0,0);for(let o=0,l=s.length;o<l;o++){let h=a[o],u=s[o];if(h===0)continue;if(ka.fromBufferAttribute(u,t),r)hr.addScaledVector(ka,h);else hr.addScaledVector(ka.sub(e),h)}e.add(hr)}return e}raycast(t,e){let i=this.geometry,n=this.material,s=this.matrixWorld;if(n===void 0)return;if(i.boundingSphere===null)i.computeBoundingSphere();if(rr.copy(i.boundingSphere),rr.applyMatrix4(s),xn.copy(t.ray).recast(t.near),rr.containsPoint(xn.origin)===!1){if(xn.intersectSphere(rr,ac)===null)return;if(xn.origin.distanceToSquared(ac)>(t.far-t.near)**2)return}if(rc.copy(s).invert(),xn.copy(t.ray).applyMatrix4(rc),i.boundingBox!==null){if(xn.intersectsBox(i.boundingBox)===!1)return}this._computeIntersections(t,e,xn)}_computeIntersections(t,e,i){let n,s=this.geometry,r=this.material,a=s.index,o=s.attributes.position,l=s.attributes.uv,h=s.attributes.uv1,u=s.attributes.normal,{groups:d,drawRange:c}=s;if(a!==null)if(Array.isArray(r))for(let p=0,y=d.length;p<y;p++){let M=d[p],m=r[M.materialIndex],f=Math.max(M.start,c.start),R=Math.min(a.count,Math.min(M.start+M.count,c.start+c.count));for(let A=f,b=R;A<b;A+=3){let E=a.getX(A),T=a.getX(A+1),P=a.getX(A+2);if(n=ur(this,m,t,i,l,h,u,E,T,P),n)n.faceIndex=Math.floor(A/3),n.face.materialIndex=M.materialIndex,e.push(n)}}else{let p=Math.max(0,c.start),y=Math.min(a.count,c.start+c.count);for(let M=p,m=y;M<m;M+=3){let f=a.getX(M),R=a.getX(M+1),A=a.getX(M+2);if(n=ur(this,r,t,i,l,h,u,f,R,A),n)n.faceIndex=Math.floor(M/3),e.push(n)}}else if(o!==void 0)if(Array.isArray(r))for(let p=0,y=d.length;p<y;p++){let M=d[p],m=r[M.materialIndex],f=Math.max(M.start,c.start),R=Math.min(o.count,Math.min(M.start+M.count,c.start+c.count));for(let A=f,b=R;A<b;A+=3){let E=A,T=A+1,P=A+2;if(n=ur(this,m,t,i,l,h,u,E,T,P),n)n.faceIndex=Math.floor(A/3),n.face.materialIndex=M.materialIndex,e.push(n)}}else{let p=Math.max(0,c.start),y=Math.min(o.count,c.start+c.count);for(let M=p,m=y;M<m;M+=3){let f=M,R=M+1,A=M+2;if(n=ur(this,r,t,i,l,h,u,f,R,A),n)n.faceIndex=Math.floor(M/3),e.push(n)}}}}function np(t,e,i,n,s,r,a,o){let l;if(e.side===1)l=n.intersectTriangle(a,r,s,!0,o);else l=n.intersectTriangle(s,r,a,e.side===0,o);if(l===null)return null;cr.copy(o),cr.applyMatrix4(t.matrixWorld);let h=i.ray.origin.distanceTo(cr);if(h<i.near||h>i.far)return null;return{distance:h,point:cr.clone(),object:t}}function ur(t,e,i,n,s,r,a,o,l,h){t.getVertexPosition(o,ar),t.getVertexPosition(l,or),t.getVertexPosition(h,lr);let u=np(t,e,i,n,ar,or,lr,oc);if(u){let d=new w;if(di.getBarycoord(oc,ar,or,lr,d),s)u.uv=di.getInterpolatedAttribute(s,o,l,h,d,new Ft);if(r)u.uv1=di.getInterpolatedAttribute(r,o,l,h,d,new Ft);if(a){if(u.normal=di.getInterpolatedAttribute(a,o,l,h,d,new w),u.normal.dot(n.direction)>0)u.normal.multiplyScalar(-1)}let c={a:o,b:l,c:h,normal:new w,materialIndex:0};di.getNormal(ar,or,lr,c.normal),u.face=c,u.barycoord=d}return u}var bs=new ee,lc=new ee,hc=new ee,sp=new ee,cc=new Ut,dr=new w,Ga=new Wi,uc=new Ut,Ha=new Ur;class Or extends Ae{constructor(t,e){super(t,e);this.isSkinnedMesh=!0,this.type="SkinnedMesh",this.bindMode="attached",this.bindMatrix=new Ut,this.bindMatrixInverse=new Ut,this.boundingBox=null,this.boundingSphere=null}computeBoundingBox(){let t=this.geometry;if(this.boundingBox===null)this.boundingBox=new rn;this.boundingBox.makeEmpty();let e=t.getAttribute("position");for(let i=0;i<e.count;i++)this.getVertexPosition(i,dr),this.boundingBox.expandByPoint(dr)}computeBoundingSphere(){let t=this.geometry;if(this.boundingSphere===null)this.boundingSphere=new Wi;this.boundingSphere.makeEmpty();let e=t.getAttribute("position");for(let i=0;i<e.count;i++)this.getVertexPosition(i,dr),this.boundingSphere.expandByPoint(dr)}copy(t,e){if(super.copy(t,e),this.bindMode=t.bindMode,this.bindMatrix.copy(t.bindMatrix),this.bindMatrixInverse.copy(t.bindMatrixInverse),this.skeleton=t.skeleton,t.boundingBox!==null)this.boundingBox=t.boundingBox.clone();if(t.boundingSphere!==null)this.boundingSphere=t.boundingSphere.clone();return this}raycast(t,e){let i=this.material,n=this.matrixWorld;if(i===void 0)return;if(this.boundingSphere===null)this.computeBoundingSphere();if(Ga.copy(this.boundingSphere),Ga.applyMatrix4(n),t.ray.intersectsSphere(Ga)===!1)return;if(uc.copy(n).invert(),Ha.copy(t.ray).applyMatrix4(uc),this.boundingBox!==null){if(Ha.intersectsBox(this.boundingBox)===!1)return}this._computeIntersections(t,e,Ha)}getVertexPosition(t,e){return super.getVertexPosition(t,e),this.applyBoneTransform(t,e),e}bind(t,e){if(this.skeleton=t,e===void 0)this.updateMatrixWorld(!0),this.skeleton.calculateInverses(),e=this.matrixWorld;this.bindMatrix.copy(e),this.bindMatrixInverse.copy(e).invert()}pose(){this.skeleton.pose()}normalizeSkinWeights(){let t=new ee,e=this.geometry.attributes.skinWeight;for(let i=0,n=e.count;i<n;i++){t.fromBufferAttribute(e,i);let s=1/t.manhattanLength();if(s!==1/0)t.multiplyScalar(s);else t.set(1,0,0,0);e.setXYZW(i,t.x,t.y,t.z,t.w)}}updateMatrixWorld(t){if(super.updateMatrixWorld(t),this.bindMode==="attached")this.bindMatrixInverse.copy(this.matrixWorld).invert();else if(this.bindMode==="detached")this.bindMatrixInverse.copy(this.bindMatrix).invert();else Pt("SkinnedMesh: Unrecognized bindMode: "+this.bindMode)}applyBoneTransform(t,e){let i=this.skeleton,n=this.geometry;if(lc.fromBufferAttribute(n.attributes.skinIndex,t),hc.fromBufferAttribute(n.attributes.skinWeight,t),e.isVector4)bs.copy(e),e.set(0,0,0,0);else bs.set(...e,1),e.set(0,0,0);bs.applyMatrix4(this.bindMatrix);for(let s=0;s<4;s++){let r=hc.getComponent(s);if(r!==0){let a=lc.getComponent(s);cc.multiplyMatrices(i.bones[a].matrixWorld,i.boneInverses[a]),e.addScaledVector(sp.copy(bs).applyMatrix4(cc),r)}}if(e.isVector4)e.w=bs.w;return e.applyMatrix4(this.bindMatrixInverse)}}class Ps extends $e{constructor(){super();this.isBone=!0,this.type="Bone"}}class Br extends We{constructor(t=null,e=1,i=1,n,s,r,a,o,l=1003,h=1003,u,d){super(null,r,a,o,l,h,n,s,u,d);this.isDataTexture=!0,this.image={data:t,width:e,height:i},this.generateMipmaps=!1,this.flipY=!1,this.unpackAlignment=1}}var dc=new Ut,rp=new Ut;class Is{constructor(t=[],e=[]){this.uuid=es(),this.bones=t.slice(0),this.boneInverses=e,this.boneMatrices=null,this.boneTexture=null,this.init()}init(){let t=this.bones,e=this.boneInverses;if(this.boneMatrices=new Float32Array(t.length*16),e.length===0)this.calculateInverses();else if(t.length!==e.length){Pt("Skeleton: Number of inverse bone matrices does not match amount of bones."),this.boneInverses=[];for(let i=0,n=this.bones.length;i<n;i++)this.boneInverses.push(new Ut)}}calculateInverses(){this.boneInverses.length=0;for(let t=0,e=this.bones.length;t<e;t++){let i=new Ut;if(this.bones[t])i.copy(this.bones[t].matrixWorld).invert();this.boneInverses.push(i)}}pose(){for(let t=0,e=this.bones.length;t<e;t++){let i=this.bones[t];if(i)i.matrixWorld.copy(this.boneInverses[t]).invert()}for(let t=0,e=this.bones.length;t<e;t++){let i=this.bones[t];if(i){if(i.parent&&i.parent.isBone)i.matrix.copy(i.parent.matrixWorld).invert(),i.matrix.multiply(i.matrixWorld);else i.matrix.copy(i.matrixWorld);i.matrix.decompose(i.position,i.quaternion,i.scale)}}}update(){let t=this.bones,e=this.boneInverses,i=this.boneMatrices,n=this.boneTexture;for(let s=0,r=t.length;s<r;s++){let a=t[s]?t[s].matrixWorld:rp;dc.multiplyMatrices(a,e[s]),dc.toArray(i,s*16)}if(n!==null)n.needsUpdate=!0}clone(){return new Is(this.bones,this.boneInverses)}computeBoneTexture(){let t=Math.sqrt(this.bones.length*4);t=Math.ceil(t/4)*4,t=Math.max(t,4);let e=new Float32Array(t*t*4);e.set(this.boneMatrices);let i=new Br(e,t,t,1023,1015);return i.needsUpdate=!0,this.boneMatrices=e,this.boneTexture=i,this}getBoneByName(t){for(let e=0,i=this.bones.length;e<i;e++){let n=this.bones[e];if(n.name===t)return n}return}dispose(){if(this.boneTexture!==null)this.boneTexture.dispose(),this.boneTexture=null}fromJSON(t,e){this.uuid=t.uuid;for(let i=0,n=t.bones.length;i<n;i++){let s=t.bones[i],r=e[s];if(r===void 0)Pt("Skeleton: No bone found with UUID:",s),r=new Ps;this.bones.push(r),this.boneInverses.push(new Ut().fromArray(t.boneInverses[i]))}return this.init(),this}toJSON(){let t={metadata:{version:4.7,type:"Skeleton",generator:"Skeleton.toJSON"},bones:[],boneInverses:[]};t.uuid=this.uuid;let e=this.bones,i=this.boneInverses;for(let n=0,s=e.length;n<s;n++){let r=e[n];t.bones.push(r.uuid);let a=i[n];t.boneInverses.push(a.toArray())}return t}}var Va=new w,ap=new w,op=new Ot;class zi{constructor(t=new w(1,0,0),e=0){this.isPlane=!0,this.normal=t,this.constant=e}set(t,e){return this.normal.copy(t),this.constant=e,this}setComponents(t,e,i,n){return this.normal.set(t,e,i),this.constant=n,this}setFromNormalAndCoplanarPoint(t,e){return this.normal.copy(t),this.constant=-e.dot(this.normal),this}setFromCoplanarPoints(t,e,i){let n=Va.subVectors(i,e).cross(ap.subVectors(t,e)).normalize();return this.setFromNormalAndCoplanarPoint(n,t),this}copy(t){return this.normal.copy(t.normal),this.constant=t.constant,this}normalize(){let t=1/this.normal.length();return this.normal.multiplyScalar(t),this.constant*=t,this}negate(){return this.constant*=-1,this.normal.negate(),this}distanceToPoint(t){return this.normal.dot(t)+this.constant}distanceToSphere(t){return this.distanceToPoint(t.center)-t.radius}projectPoint(t,e){return e.copy(t).addScaledVector(this.normal,-this.distanceToPoint(t))}intersectLine(t,e,i=!0){let n=t.delta(Va),s=this.normal.dot(n);if(s===0){if(this.distanceToPoint(t.start)===0)return e.copy(t.start);return null}let r=-(t.start.dot(this.normal)+this.constant)/s;if(i===!0&&(r<0||r>1))return null;return e.copy(t.start).addScaledVector(n,r)}intersectsLine(t){let e=this.distanceToPoint(t.start),i=this.distanceToPoint(t.end);return e<0&&i>0||i<0&&e>0}intersectsBox(t){return t.intersectsPlane(this)}intersectsSphere(t){return t.intersectsPlane(this)}coplanarPoint(t){return t.copy(this.normal).multiplyScalar(-this.constant)}applyMatrix4(t,e){let i=e||op.getNormalMatrix(t),n=this.coplanarPoint(Va).applyMatrix4(t),s=this.normal.applyMatrix3(i).normalize();return this.constant=-n.dot(s),this}translate(t){return this.constant-=t.dot(this.normal),this}equals(t){return t.normal.equals(this.normal)&&t.constant===this.constant}clone(){return new this.constructor().copy(this)}}var _n=new Wi,lp=new Ft(0.5,0.5),fr=new w;class zr{constructor(t=new zi,e=new zi,i=new zi,n=new zi,s=new zi,r=new zi){this.planes=[t,e,i,n,s,r]}set(t,e,i,n,s,r){let a=this.planes;return a[0].copy(t),a[1].copy(e),a[2].copy(i),a[3].copy(n),a[4].copy(s),a[5].copy(r),this}copy(t){let e=this.planes;for(let i=0;i<6;i++)e[i].copy(t.planes[i]);return this}setFromProjectionMatrix(t,e=2000,i=!1){let n=this.planes,s=t.elements,r=s[0],a=s[1],o=s[2],l=s[3],h=s[4],u=s[5],d=s[6],c=s[7],p=s[8],y=s[9],M=s[10],m=s[11],f=s[12],R=s[13],A=s[14],b=s[15];if(n[0].setComponents(l-r,c-h,m-p,b-f).normalize(),n[1].setComponents(l+r,c+h,m+p,b+f).normalize(),n[2].setComponents(l+a,c+u,m+y,b+R).normalize(),n[3].setComponents(l-a,c-u,m-y,b-R).normalize(),i)n[4].setComponents(o,d,M,A).normalize(),n[5].setComponents(l-o,c-d,m-M,b-A).normalize();else if(n[4].setComponents(l-o,c-d,m-M,b-A).normalize(),e===2000)n[5].setComponents(l+o,c+d,m+M,b+A).normalize();else if(e===2001)n[5].setComponents(o,d,M,A).normalize();else throw Error("THREE.Frustum.setFromProjectionMatrix(): Invalid coordinate system: "+e);return this}intersectsObject(t){if(t.boundingSphere!==void 0){if(t.boundingSphere===null)t.computeBoundingSphere();_n.copy(t.boundingSphere).applyMatrix4(t.matrixWorld)}else{let e=t.geometry;if(e.boundingSphere===null)e.computeBoundingSphere();_n.copy(e.boundingSphere).applyMatrix4(t.matrixWorld)}return this.intersectsSphere(_n)}intersectsSprite(t){_n.center.set(0,0,0);let e=lp.distanceTo(t.center);return _n.radius=0.7071067811865476+e,_n.applyMatrix4(t.matrixWorld),this.intersectsSphere(_n)}intersectsSphere(t){let e=this.planes,i=t.center,n=-t.radius;for(let s=0;s<6;s++)if(e[s].distanceToPoint(i)<n)return!1;return!0}intersectsBox(t){let e=this.planes;for(let i=0;i<6;i++){let n=e[i];if(fr.x=n.normal.x>0?t.max.x:t.min.x,fr.y=n.normal.y>0?t.max.y:t.min.y,fr.z=n.normal.z>0?t.max.z:t.min.z,n.distanceToPoint(fr)<0)return!1}return!0}containsPoint(t){let e=this.planes;for(let i=0;i<6;i++)if(e[i].distanceToPoint(t)<0)return!1;return!0}clone(){return new this.constructor().copy(this)}}class kr extends We{constructor(t=[],e=301,i,n,s,r,a,o,l,h){super(t,e,i,n,s,r,a,o,l,h);this.isCubeTexture=!0,this.flipY=!1}get images(){return this.image}set images(t){this.image=t}}class an extends We{constructor(t,e,i=1014,n,s,r,a=1003,o=1003,l,h=1026,u=1){if(h!==1026&&h!==1027)throw Error("THREE.DepthTexture: format must be either THREE.DepthFormat or THREE.DepthStencilFormat");let d={width:t,height:e,depth:u};super(d,n,s,r,a,o,h,i,l);this.isDepthTexture=!0,this.flipY=!1,this.generateMipmaps=!1,this.compareFunction=null}copy(t){return super.copy(t),this.source=new Rs(Object.assign({},t.image)),this.compareFunction=t.compareFunction,this}toJSON(t){let e=super.toJSON(t);if(this.compareFunction!==null)e.compareFunction=this.compareFunction;return e}}class Ko extends an{constructor(t,e=1014,i=301,n,s,r=1003,a=1003,o,l=1026){let h={width:t,height:t,depth:1},u=[h,h,h,h,h,h];super(t,t,e,i,n,s,r,a,o,l);this.image=u,this.isCubeDepthTexture=!0,this.isCubeTexture=!0}get images(){return this.image}set images(t){this.image=t}}class Gr extends We{constructor(t=null){super();this.sourceTexture=t,this.isExternalTexture=!0}copy(t){return super.copy(t),this.sourceTexture=t.sourceTexture,this}}class on extends Qe{constructor(t=1,e=1,i=1,n=1,s=1,r=1){super();this.type="BoxGeometry",this.parameters={width:t,height:e,depth:i,widthSegments:n,heightSegments:s,depthSegments:r};let a=this;n=Math.floor(n),s=Math.floor(s),r=Math.floor(r);let o=[],l=[],h=[],u=[],d=0,c=0;p("z","y","x",-1,-1,i,e,t,r,s,0),p("z","y","x",1,-1,i,e,-t,r,s,1),p("x","z","y",1,1,t,i,e,n,r,2),p("x","z","y",1,-1,t,i,-e,n,r,3),p("x","y","z",1,-1,t,e,i,n,s,4),p("x","y","z",-1,-1,t,e,-i,n,s,5),this.setIndex(o),this.setAttribute("position",new ze(l,3)),this.setAttribute("normal",new ze(h,3)),this.setAttribute("uv",new ze(u,2));function p(y,M,m,f,R,A,b,E,T,P,x){let S=A/T,V=b/P,C=A/2,G=b/2,J=E/2,k=T+1,q=P+1,W=0,O=0,Q=new w;for(let et=0;et<q;et++){let lt=et*V-G;for(let wt=0;wt<k;wt++){let Mt=wt*S-C;Q[y]=Mt*f,Q[M]=lt*R,Q[m]=J,l.push(Q.x,Q.y,Q.z),Q[y]=0,Q[M]=0,Q[m]=E>0?1:-1,h.push(Q.x,Q.y,Q.z),u.push(wt/T),u.push(1-et/P),W+=1}}for(let et=0;et<P;et++)for(let lt=0;lt<T;lt++){let wt=d+lt+k*et,Mt=d+lt+k*(et+1),ve=d+(lt+1)+k*(et+1),he=d+(lt+1)+k*et;o.push(wt,Mt,he),o.push(Mt,ve,he),O+=6}a.addGroup(c,O,x),c+=O,d+=W}}copy(t){return super.copy(t),this.parameters=Object.assign({},t.parameters),this}static fromJSON(t){return new on(t.width,t.height,t.depth,t.widthSegments,t.heightSegments,t.depthSegments)}}class Hr{constructor(){this.type="Curve",this.arcLengthDivisions=200,this.needsUpdate=!1,this.cacheArcLengths=null}getPoint(){Pt("Curve: .getPoint() not implemented.")}getPointAt(t,e){let i=this.getUtoTmapping(t);return this.getPoint(i,e)}getPoints(t=5){let e=[];for(let i=0;i<=t;i++)e.push(this.getPoint(i/t));return e}getSpacedPoints(t=5){let e=[];for(let i=0;i<=t;i++)e.push(this.getPointAt(i/t));return e}getLength(){let t=this.getLengths();return t[t.length-1]}getLengths(t=this.arcLengthDivisions){if(this.cacheArcLengths&&this.cacheArcLengths.length===t+1&&!this.needsUpdate)return this.cacheArcLengths;this.needsUpdate=!1;let e=[],i,n=this.getPoint(0),s=0;e.push(0);for(let r=1;r<=t;r++)i=this.getPoint(r/t),s+=i.distanceTo(n),e.push(s),n=i;return this.cacheArcLengths=e,e}updateArcLengths(){this.needsUpdate=!0,this.getLengths()}getUtoTmapping(t,e=null){let i=this.getLengths(),n=0,s=i.length,r;if(e)r=e;else r=t*i[s-1];let a=0,o=s-1,l;while(a<=o)if(n=Math.floor(a+(o-a)/2),l=i[n]-r,l<0)a=n+1;else if(l>0)o=n-1;else{o=n;break}if(n=o,i[n]===r)return n/(s-1);let h=i[n],d=i[n+1]-h,c=(r-h)/d;return(n+c)/(s-1)}getTangent(t,e){let n=t-0.0001,s=t+0.0001;if(n<0)n=0;if(s>1)s=1;let r=this.getPoint(n),a=this.getPoint(s),o=e||(r.isVector2?new Ft:new w);return o.copy(a).sub(r).normalize(),o}getTangentAt(t,e){let i=this.getUtoTmapping(t);return this.getTangent(i,e)}computeFrenetFrames(t,e=!1){let i=new w,n=[],s=[],r=[],a=new w,o=new Ut;for(let c=0;c<=t;c++){let p=c/t;n[c]=this.getTangentAt(p,new w)}s[0]=new w,r[0]=new w;let l=Number.MAX_VALUE,h=Math.abs(n[0].x),u=Math.abs(n[0].y),d=Math.abs(n[0].z);if(h<=l)l=h,i.set(1,0,0);if(u<=l)l=u,i.set(0,1,0);if(d<=l)i.set(0,0,1);a.crossVectors(n[0],i).normalize(),s[0].crossVectors(n[0],a),r[0].crossVectors(n[0],s[0]);for(let c=1;c<=t;c++){if(s[c]=s[c-1].clone(),r[c]=r[c-1].clone(),a.crossVectors(n[c-1],n[c]),a.length()>Number.EPSILON){a.normalize();let p=Math.acos(Xt(n[c-1].dot(n[c]),-1,1));s[c].applyMatrix4(o.makeRotationAxis(a,p))}r[c].crossVectors(n[c],s[c])}if(e===!0){let c=Math.acos(Xt(s[0].dot(s[t]),-1,1));if(c/=t,n[0].dot(a.crossVectors(s[0],s[t]))>0)c=-c;for(let p=1;p<=t;p++)s[p].applyMatrix4(o.makeRotationAxis(n[p],c*p)),r[p].crossVectors(n[p],s[p])}return{tangents:n,normals:s,binormals:r}}clone(){return new this.constructor().copy(this)}copy(t){return this.arcLengthDivisions=t.arcLengthDivisions,this}toJSON(){let t={metadata:{version:4.7,type:"Curve",generator:"Curve.toJSON"}};return t.arcLengthDivisions=this.arcLengthDivisions,t.type=this.type,t}fromJSON(t){return this.arcLengthDivisions=t.arcLengthDivisions,this}}function jo(){let t=0,e=0,i=0,n=0;function s(r,a,o,l){t=r,e=o,i=-3*r+3*a-2*o-l,n=2*r-2*a+o+l}return{initCatmullRom:function(r,a,o,l,h){s(a,o,h*(o-r),h*(l-a))},initNonuniformCatmullRom:function(r,a,o,l,h,u,d){let c=(a-r)/h-(o-r)/(h+u)+(o-a)/u,p=(o-a)/u-(l-a)/(u+d)+(l-o)/d;c*=u,p*=u,s(a,o,c,p)},calc:function(r){let a=r*r,o=a*r;return t+e*r+i*a+n*o}}}var fc=new w,pc=new w,Wa=new jo,Xa=new jo,qa=new jo;class Vr extends Hr{constructor(t=[],e=!1,i="centripetal",n=0.5){super();this.isCatmullRomCurve3=!0,this.type="CatmullRomCurve3",this.points=t,this.closed=e,this.curveType=i,this.tension=n}getPoint(t,e=new w){let i=e,n=this.points,s=n.length,r=(s-(this.closed?0:1))*t,a=Math.floor(r),o=r-a;if(this.closed)a+=a>0?0:(Math.floor(Math.abs(a)/s)+1)*s;else if(o===0&&a===s-1)a=s-2,o=1;let l,h;if(this.closed||a>0)l=n[(a-1)%s];else pc.subVectors(n[0],n[1]).add(n[0]),l=pc;let u=n[a%s],d=n[(a+1)%s];if(this.closed||a+2<s)h=n[(a+2)%s];else fc.subVectors(n[s-1],n[s-2]).add(n[s-1]),h=fc;if(this.curveType==="centripetal"||this.curveType==="chordal"){let c=this.curveType==="chordal"?0.5:0.25,p=Math.pow(l.distanceToSquared(u),c),y=Math.pow(u.distanceToSquared(d),c),M=Math.pow(d.distanceToSquared(h),c);if(y<0.0001)y=1;if(p<0.0001)p=y;if(M<0.0001)M=y;Wa.initNonuniformCatmullRom(l.x,u.x,d.x,h.x,p,y,M),Xa.initNonuniformCatmullRom(l.y,u.y,d.y,h.y,p,y,M),qa.initNonuniformCatmullRom(l.z,u.z,d.z,h.z,p,y,M)}else if(this.curveType==="catmullrom")Wa.initCatmullRom(l.x,u.x,d.x,h.x,this.tension),Xa.initCatmullRom(l.y,u.y,d.y,h.y,this.tension),qa.initCatmullRom(l.z,u.z,d.z,h.z,this.tension);return i.set(Wa.calc(o),Xa.calc(o),qa.calc(o)),i}copy(t){super.copy(t),this.points=[];for(let e=0,i=t.points.length;e<i;e++){let n=t.points[e];this.points.push(n.clone())}return this.closed=t.closed,this.curveType=t.curveType,this.tension=t.tension,this}toJSON(){let t=super.toJSON();t.points=[];for(let e=0,i=this.points.length;e<i;e++){let n=this.points[e];t.points.push(n.toArray())}return t.closed=this.closed,t.curveType=this.curveType,t.tension=this.tension,t}fromJSON(t){super.fromJSON(t),this.points=[];for(let e=0,i=t.points.length;e<i;e++){let n=t.points[e];this.points.push(new w().fromArray(n))}return this.closed=t.closed,this.curveType=t.curveType,this.tension=t.tension,this}}function mc(t,e,i,n,s){let r=(n-e)*0.5,a=(s-i)*0.5,o=t*t,l=t*o;return(2*i-2*n+r+a)*l+(-3*i+3*n-2*r-a)*o+r*t+i}class Wr extends Hr{constructor(t=[]){super();this.isSplineCurve=!0,this.type="SplineCurve",this.points=t}getPoint(t,e=new Ft){let i=e,n=this.points,s=(n.length-1)*t,r=Math.floor(s),a=s-r,o=n[r===0?r:r-1],l=n[r],h=n[r>n.length-2?n.length-1:r+1],u=n[r>n.length-3?n.length-1:r+2];return i.set(mc(a,o.x,l.x,h.x,u.x),mc(a,o.y,l.y,h.y,u.y)),i}copy(t){super.copy(t),this.points=[];for(let e=0,i=t.points.length;e<i;e++){let n=t.points[e];this.points.push(n.clone())}return this}toJSON(){let t=super.toJSON();t.points=[];for(let e=0,i=this.points.length;e<i;e++){let n=this.points[e];t.points.push(n.toArray())}return t}fromJSON(t){super.fromJSON(t),this.points=[];for(let e=0,i=t.points.length;e<i;e++){let n=t.points[e];this.points.push(new Ft().fromArray(n))}return this}}class Ls extends Qe{constructor(t=[new Ft(0,-0.5),new Ft(0.5,0),new Ft(0,0.5)],e=12,i=0,n=Math.PI*2){super();this.type="LatheGeometry",this.parameters={points:t,segments:e,phiStart:i,phiLength:n},e=Math.floor(e),n=Xt(n,0,Math.PI*2);let s=[],r=[],a=[],o=[],l=[],h=1/e,u=new w,d=new Ft,c=new w,p=new w,y=new w,M=0,m=0;for(let f=0;f<=t.length-1;f++)switch(f){case 0:M=t[f+1].x-t[f].x,m=t[f+1].y-t[f].y,c.x=m*1,c.y=-M,c.z=m*0,y.copy(c),c.normalize(),o.push(c.x,c.y,c.z);break;case t.length-1:o.push(y.x,y.y,y.z);break;default:M=t[f+1].x-t[f].x,m=t[f+1].y-t[f].y,c.x=m*1,c.y=-M,c.z=m*0,p.copy(c),c.x+=y.x,c.y+=y.y,c.z+=y.z,c.normalize(),o.push(c.x,c.y,c.z),y.copy(p)}for(let f=0;f<=e;f++){let R=i+f*h*n,A=Math.sin(R),b=Math.cos(R);for(let E=0;E<=t.length-1;E++){u.x=t[E].x*A,u.y=t[E].y,u.z=t[E].x*b,r.push(u.x,u.y,u.z),d.x=f/e,d.y=E/(t.length-1),a.push(d.x,d.y);let T=o[3*E+0]*A,P=o[3*E+1],x=o[3*E+0]*b;l.push(T,P,x)}}for(let f=0;f<e;f++)for(let R=0;R<t.length-1;R++){let A=R+f*t.length,b=A,E=A+t.length,T=A+t.length+1,P=A+1;s.push(b,E,P),s.push(T,P,E)}this.setIndex(s),this.setAttribute("position",new ze(r,3)),this.setAttribute("uv",new ze(a,2)),this.setAttribute("normal",new ze(l,3))}copy(t){return super.copy(t),this.parameters=Object.assign({},t.parameters),this}static fromJSON(t){return new Ls(t.points,t.segments,t.phiStart,t.phiLength)}}class Tn extends Qe{constructor(t=1,e=1,i=1,n=1){super();this.type="PlaneGeometry",this.parameters={width:t,height:e,widthSegments:i,heightSegments:n};let s=t/2,r=e/2,a=Math.floor(i),o=Math.floor(n),l=a+1,h=o+1,u=t/a,d=e/o,c=[],p=[],y=[],M=[];for(let m=0;m<h;m++){let f=m*d-r;for(let R=0;R<l;R++){let A=R*u-s;p.push(A,-f,0),y.push(0,0,1),M.push(R/a),M.push(1-m/o)}}for(let m=0;m<o;m++)for(let f=0;f<a;f++){let R=f+l*m,A=f+l*(m+1),b=f+1+l*(m+1),E=f+1+l*m;c.push(R,A,E),c.push(A,b,E)}this.setIndex(c),this.setAttribute("position",new ze(p,3)),this.setAttribute("normal",new ze(y,3)),this.setAttribute("uv",new ze(M,2))}copy(t){return super.copy(t),this.parameters=Object.assign({},t.parameters),this}static fromJSON(t){return new Tn(t.width,t.height,t.widthSegments,t.heightSegments)}}class ns extends Qe{constructor(t=1,e=32,i=16,n=0,s=Math.PI*2,r=0,a=Math.PI){super();this.type="SphereGeometry",this.parameters={radius:t,widthSegments:e,heightSegments:i,phiStart:n,phiLength:s,thetaStart:r,thetaLength:a},e=Math.max(3,Math.floor(e)),i=Math.max(2,Math.floor(i));let o=Math.min(r+a,Math.PI),l=0,h=[],u=new w,d=new w,c=[],p=[],y=[],M=[];for(let m=0;m<=i;m++){let f=[],R=m/i,A=r+R*a,b=t*Math.cos(A),E=Math.sqrt(t*t-b*b),T=0;if(m===0&&r===0)T=0.5/e;else if(m===i&&o===Math.PI)T=-0.5/e;for(let P=0;P<=e;P++){let x=P/e,S=n+x*s;u.x=-E*Math.cos(S),u.y=b,u.z=E*Math.sin(S),p.push(u.x,u.y,u.z),d.copy(u).normalize(),y.push(d.x,d.y,d.z),M.push(x+T,1-R),f.push(l++)}h.push(f)}for(let m=0;m<i;m++)for(let f=0;f<e;f++){let R=h[m][f+1],A=h[m][f],b=h[m+1][f],E=h[m+1][f+1];if(m!==0||r>0)c.push(R,A,E);if(m!==i-1||o<Math.PI)c.push(A,b,E)}this.setIndex(c),this.setAttribute("position",new ze(p,3)),this.setAttribute("normal",new ze(y,3)),this.setAttribute("uv",new ze(M,2))}copy(t){return super.copy(t),this.parameters=Object.assign({},t.parameters),this}static fromJSON(t){return new ns(t.radius,t.widthSegments,t.heightSegments,t.phiStart,t.phiLength,t.thetaStart,t.thetaLength)}}function An(t){let e={};for(let i in t){e[i]={};for(let n in t[i]){let s=t[i][n];if(gc(s))if(s.isRenderTargetTexture)Pt("UniformsUtils: Textures of render targets cannot be cloned via cloneUniforms() or mergeUniforms()."),e[i][n]=null;else e[i][n]=s.clone();else if(Array.isArray(s))if(gc(s[0])){let r=[];for(let a=0,o=s.length;a<o;a++)r[a]=s[a].clone();e[i][n]=r}else e[i][n]=s.slice();else e[i][n]=s}}return e}function Ye(t){let e={};for(let i=0;i<t.length;i++){let n=An(t[i]);for(let s in n)e[s]=n[s]}return e}function gc(t){return t&&(t.isColor||t.isMatrix3||t.isMatrix4||t.isVector2||t.isVector3||t.isVector4||t.isTexture||t.isQuaternion)}function hp(t){let e=[];for(let i=0;i<t.length;i++)e.push(t[i].clone());return e}function Qo(t){let e=t.getRenderTarget();if(e===null)return t.outputColorSpace;if(e.isXRRenderTarget===!0)return e.texture.colorSpace;return $t.workingColorSpace}var Su={clone:An,merge:Ye},cp=`void main() {
	gl_Position = projectionMatrix * modelViewMatrix * vec4( position, 1.0 );
}`,up=`void main() {
	gl_FragColor = vec4( 1.0, 0.0, 0.0, 1.0 );
}`;class Oe extends is{constructor(t){super();if(this.isShaderMaterial=!0,this.type="ShaderMaterial",this.defines={},this.uniforms={},this.uniformsGroups=[],this.vertexShader=cp,this.fragmentShader=up,this.linewidth=1,this.wireframe=!1,this.wireframeLinewidth=1,this.fog=!1,this.lights=!1,this.clipping=!1,this.forceSinglePass=!0,this.extensions={clipCullDistance:!1,multiDraw:!1},this.defaultAttributeValues={color:[1,1,1],uv:[0,0],uv1:[0,0]},this.index0AttributeName=void 0,this.uniformsNeedUpdate=!1,this.glslVersion=null,t!==void 0)this.setValues(t)}copy(t){return super.copy(t),this.fragmentShader=t.fragmentShader,this.vertexShader=t.vertexShader,this.uniforms=An(t.uniforms),this.uniformsGroups=hp(t.uniformsGroups),this.defines=Object.assign({},t.defines),this.wireframe=t.wireframe,this.wireframeLinewidth=t.wireframeLinewidth,this.fog=t.fog,this.lights=t.lights,this.clipping=t.clipping,this.extensions=Object.assign({},t.extensions),this.glslVersion=t.glslVersion,this.defaultAttributeValues=Object.assign({},t.defaultAttributeValues),this.index0AttributeName=t.index0AttributeName,this.uniformsNeedUpdate=t.uniformsNeedUpdate,this}toJSON(t){let e=super.toJSON(t);e.glslVersion=this.glslVersion,e.uniforms={};for(let n in this.uniforms){let r=this.uniforms[n].value;if(r&&r.isTexture)e.uniforms[n]={type:"t",value:r.toJSON(t).uuid};else if(r&&r.isColor)e.uniforms[n]={type:"c",value:r.getHex()};else if(r&&r.isVector2)e.uniforms[n]={type:"v2",value:r.toArray()};else if(r&&r.isVector3)e.uniforms[n]={type:"v3",value:r.toArray()};else if(r&&r.isVector4)e.uniforms[n]={type:"v4",value:r.toArray()};else if(r&&r.isMatrix3)e.uniforms[n]={type:"m3",value:r.toArray()};else if(r&&r.isMatrix4)e.uniforms[n]={type:"m4",value:r.toArray()};else e.uniforms[n]={value:r}}if(Object.keys(this.defines).length>0)e.defines=this.defines;e.vertexShader=this.vertexShader,e.fragmentShader=this.fragmentShader,e.lights=this.lights,e.clipping=this.clipping;let i={};for(let n in this.extensions)if(this.extensions[n]===!0)i[n]=!0;if(Object.keys(i).length>0)e.extensions=i;return e}fromJSON(t,e){if(super.fromJSON(t,e),t.uniforms!==void 0)for(let i in t.uniforms){let n=t.uniforms[i];switch(this.uniforms[i]={},n.type){case"t":this.uniforms[i].value=e[n.value]||null;break;case"c":this.uniforms[i].value=new Gt().setHex(n.value);break;case"v2":this.uniforms[i].value=new Ft().fromArray(n.value);break;case"v3":this.uniforms[i].value=new w().fromArray(n.value);break;case"v4":this.uniforms[i].value=new ee().fromArray(n.value);break;case"m3":this.uniforms[i].value=new Ot().fromArray(n.value);break;case"m4":this.uniforms[i].value=new Ut().fromArray(n.value);break;default:this.uniforms[i].value=n.value}}if(t.defines!==void 0)this.defines=t.defines;if(t.vertexShader!==void 0)this.vertexShader=t.vertexShader;if(t.fragmentShader!==void 0)this.fragmentShader=t.fragmentShader;if(t.glslVersion!==void 0)this.glslVersion=t.glslVersion;if(t.extensions!==void 0)for(let i in t.extensions)this.extensions[i]=t.extensions[i];if(t.lights!==void 0)this.lights=t.lights;if(t.clipping!==void 0)this.clipping=t.clipping;return this}}class tl extends Oe{constructor(t){super(t);this.isRawShaderMaterial=!0,this.type="RawShaderMaterial"}}class el extends is{constructor(t){super();this.isMeshDepthMaterial=!0,this.type="MeshDepthMaterial",this.depthPacking=3200,this.map=null,this.alphaMap=null,this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.wireframe=!1,this.wireframeLinewidth=1,this.setValues(t)}copy(t){return super.copy(t),this.depthPacking=t.depthPacking,this.map=t.map,this.alphaMap=t.alphaMap,this.displacementMap=t.displacementMap,this.displacementScale=t.displacementScale,this.displacementBias=t.displacementBias,this.wireframe=t.wireframe,this.wireframeLinewidth=t.wireframeLinewidth,this}}class il extends is{constructor(t){super();this.isMeshDistanceMaterial=!0,this.type="MeshDistanceMaterial",this.map=null,this.alphaMap=null,this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.setValues(t)}copy(t){return super.copy(t),this.map=t.map,this.alphaMap=t.alphaMap,this.displacementMap=t.displacementMap,this.displacementScale=t.displacementScale,this.displacementBias=t.displacementBias,this}}function pr(t,e){if(!t||t.constructor===e)return t;if(typeof e.BYTES_PER_ELEMENT==="number")return new e(t);return Array.prototype.slice.call(t)}class Rn{constructor(t,e,i,n){this.parameterPositions=t,this._cachedIndex=0,this.resultBuffer=n!==void 0?n:new e.constructor(i),this.sampleValues=e,this.valueSize=i,this.settings=null,this.DefaultSettings_={}}evaluate(t){let e=this.parameterPositions,i=this._cachedIndex,n=e[i],s=e[i-1];i:{t:{let r;e:{n:if(!(t<n)){for(let a=i+2;;){if(n===void 0){if(t<s)break n;return i=e.length,this._cachedIndex=i,this.copySampleValue_(i-1)}if(i===a)break;if(s=n,n=e[++i],t<n)break t}r=e.length;break e}if(!(t>=s)){let a=e[1];if(t<a)i=2,s=a;for(let o=i-2;;){if(s===void 0)return this._cachedIndex=0,this.copySampleValue_(0);if(i===o)break;if(n=s,s=e[--i-1],t>=s)break t}r=i,i=0;break e}break i}while(i<r){let a=i+r>>>1;if(t<e[a])r=a;else i=a+1}if(n=e[i],s=e[i-1],s===void 0)return this._cachedIndex=0,this.copySampleValue_(0);if(n===void 0)return i=e.length,this._cachedIndex=i,this.copySampleValue_(i-1)}this._cachedIndex=i,this.intervalChanged_(i,s,n)}return this.interpolate_(i,s,t,n)}getSettings_(){return this.settings||this.DefaultSettings_}copySampleValue_(t){let e=this.resultBuffer,i=this.sampleValues,n=this.valueSize,s=t*n;for(let r=0;r!==n;++r)e[r]=i[s+r];return e}interpolate_(){throw Error("THREE.Interpolant: Call to abstract method.")}intervalChanged_(){}}class nl extends Rn{constructor(t,e,i,n){super(t,e,i,n);this._weightPrev=-0,this._offsetPrev=-0,this._weightNext=-0,this._offsetNext=-0,this.DefaultSettings_={endingStart:2400,endingEnd:2400}}intervalChanged_(t,e,i){let n=this.parameterPositions,s=t-2,r=t+1,a=n[s],o=n[r];if(a===void 0)switch(this.getSettings_().endingStart){case 2401:s=t,a=2*e-i;break;case 2402:s=n.length-2,a=e+n[s]-n[s+1];break;default:s=t,a=i}if(o===void 0)switch(this.getSettings_().endingEnd){case 2401:r=t,o=2*i-e;break;case 2402:r=1,o=i+n[1]-n[0];break;default:r=t-1,o=e}let l=(i-e)*0.5,h=this.valueSize;this._weightPrev=l/(e-a),this._weightNext=l/(o-i),this._offsetPrev=s*h,this._offsetNext=r*h}interpolate_(t,e,i,n){let s=this.resultBuffer,r=this.sampleValues,a=this.valueSize,o=t*a,l=o-a,h=this._offsetPrev,u=this._offsetNext,d=this._weightPrev,c=this._weightNext,p=(i-e)/(n-e),y=p*p,M=y*p,m=-d*M+2*d*y-d*p,f=(1+d)*M+(-1.5-2*d)*y+(-0.5+d)*p+1,R=(-1-c)*M+(1.5+c)*y+0.5*p,A=c*M-c*y;for(let b=0;b!==a;++b)s[b]=m*r[h+b]+f*r[l+b]+R*r[o+b]+A*r[u+b];return s}}class sl extends Rn{constructor(t,e,i,n){super(t,e,i,n)}interpolate_(t,e,i,n){let s=this.resultBuffer,r=this.sampleValues,a=this.valueSize,o=t*a,l=o-a,h=(i-e)/(n-e),u=1-h;for(let d=0;d!==a;++d)s[d]=r[l+d]*u+r[o+d]*h;return s}}class rl extends Rn{constructor(t,e,i,n){super(t,e,i,n)}interpolate_(t){return this.copySampleValue_(t-1)}}class al extends Rn{interpolate_(t,e,i,n){let s=this.resultBuffer,r=this.sampleValues,a=this.valueSize,o=t*a,l=o-a,h=this.inTangents,u=this.outTangents;if(!h||!u){let p=(i-e)/(n-e),y=1-p;for(let M=0;M!==a;++M)s[M]=r[l+M]*y+r[o+M]*p;return s}let d=a*2,c=t-1;for(let p=0;p!==a;++p){let y=r[l+p],M=r[o+p],m=c*d+p*2,f=u[m],R=u[m+1],A=t*d+p*2,b=h[A],E=h[A+1],T=(i-e)/(n-e),P,x,S,V,C;for(let G=0;G<8;G++){P=T*T,x=P*T,S=1-T,V=S*S,C=V*S;let k=C*e+3*V*T*f+3*S*P*b+x*n-i;if(Math.abs(k)<0.0000000001)break;let q=3*V*(f-e)+6*S*T*(b-f)+3*P*(n-b);if(Math.abs(q)<0.0000000001)break;T=T-k/q,T=Math.max(0,Math.min(1,T))}s[p]=C*y+3*V*T*R+3*S*P*E+x*M}return s}}class mi{constructor(t,e,i,n){if(t===void 0)throw Error("THREE.KeyframeTrack: track name is undefined");if(e===void 0||e.length===0)throw Error("THREE.KeyframeTrack: no keyframes in track named "+t);this.name=t,this.times=pr(e,this.TimeBufferType),this.values=pr(i,this.ValueBufferType),this.setInterpolation(n||this.DefaultInterpolation)}static toJSON(t){let e=t.constructor,i;if(e.toJSON!==this.toJSON)i=e.toJSON(t);else{i={name:t.name,times:pr(t.times,Array),values:pr(t.values,Array)};let n=t.getInterpolation();if(n!==t.DefaultInterpolation)i.interpolation=n}return i.type=t.ValueTypeName,i}InterpolantFactoryMethodDiscrete(t){return new rl(this.times,this.values,this.getValueSize(),t)}InterpolantFactoryMethodLinear(t){return new sl(this.times,this.values,this.getValueSize(),t)}InterpolantFactoryMethodSmooth(t){return new nl(this.times,this.values,this.getValueSize(),t)}InterpolantFactoryMethodBezier(t){let e=new al(this.times,this.values,this.getValueSize(),t);if(this.settings)e.inTangents=this.settings.inTangents,e.outTangents=this.settings.outTangents;return e}setInterpolation(t){let e;switch(t){case 2300:e=this.InterpolantFactoryMethodDiscrete;break;case 2301:e=this.InterpolantFactoryMethodLinear;break;case 2302:e=this.InterpolantFactoryMethodSmooth;break;case 2303:e=this.InterpolantFactoryMethodBezier;break}if(e===void 0){let i="unsupported interpolation for "+this.ValueTypeName+" keyframe track named "+this.name;if(this.createInterpolant===void 0)if(t!==this.DefaultInterpolation)this.setInterpolation(this.DefaultInterpolation);else throw Error(i);return Pt("KeyframeTrack:",i),this}return this.createInterpolant=e,this}getInterpolation(){switch(this.createInterpolant){case this.InterpolantFactoryMethodDiscrete:return 2300;case this.InterpolantFactoryMethodLinear:return 2301;case this.InterpolantFactoryMethodSmooth:return 2302;case this.InterpolantFactoryMethodBezier:return 2303}}getValueSize(){return this.values.length/this.times.length}shift(t){if(t!==0){let e=this.times;for(let i=0,n=e.length;i!==n;++i)e[i]+=t}return this}scale(t){if(t!==1){let e=this.times;for(let i=0,n=e.length;i!==n;++i)e[i]*=t}return this}trim(t,e){let i=this.times,n=i.length,s=0,r=n-1;while(s!==n&&i[s]<t)++s;while(r!==-1&&i[r]>e)--r;if(++r,s!==0||r!==n){if(s>=r)r=Math.max(r,1),s=r-1;let a=this.getValueSize();this.times=i.slice(s,r),this.values=this.values.slice(s*a,r*a)}return this}validate(){let t=!0,e=this.getValueSize();if(e-Math.floor(e)!==0)Dt("KeyframeTrack: Invalid value size in track.",this),t=!1;let i=this.times,n=this.values,s=i.length;if(s===0)Dt("KeyframeTrack: Track is empty.",this),t=!1;let r=null;for(let a=0;a!==s;a++){let o=i[a];if(typeof o==="number"&&isNaN(o)){Dt("KeyframeTrack: Time is not a valid number.",this,a,o),t=!1;break}if(r!==null&&r>o){Dt("KeyframeTrack: Out of order keys.",this,a,o,r),t=!1;break}r=o}if(n!==void 0){if(Gf(n))for(let a=0,o=n.length;a!==o;++a){let l=n[a];if(isNaN(l)){Dt("KeyframeTrack: Value is not a valid number.",this,a,l),t=!1;break}}}return t}optimize(){let t=this.times.slice(),e=this.values.slice(),i=this.getValueSize(),n=this.getInterpolation()===2302,s=t.length-1,r=1;for(let a=1;a<s;++a){let o=!1,l=t[a],h=t[a+1];if(l!==h&&(a!==1||l!==t[0]))if(!n){let u=a*i,d=u-i,c=u+i;for(let p=0;p!==i;++p){let y=e[u+p];if(y!==e[d+p]||y!==e[c+p]){o=!0;break}}}else o=!0;if(o){if(a!==r){t[r]=t[a];let u=a*i,d=r*i;for(let c=0;c!==i;++c)e[d+c]=e[u+c]}++r}}if(s>0){t[r]=t[s];for(let a=s*i,o=r*i,l=0;l!==i;++l)e[o+l]=e[a+l];++r}if(r!==t.length)this.times=t.slice(0,r),this.values=e.slice(0,r*i);else this.times=t,this.values=e;return this}clone(){let t=this.times.slice(),e=this.values.slice(),n=new this.constructor(this.name,t,e);return n.createInterpolant=this.createInterpolant,n}}mi.prototype.ValueTypeName="";mi.prototype.TimeBufferType=Float32Array;mi.prototype.ValueBufferType=Float32Array;mi.prototype.DefaultInterpolation=2301;class Cn extends mi{constructor(t,e,i){super(t,e,i)}}Cn.prototype.ValueTypeName="bool";Cn.prototype.ValueBufferType=Array;Cn.prototype.DefaultInterpolation=2300;Cn.prototype.InterpolantFactoryMethodLinear=void 0;Cn.prototype.InterpolantFactoryMethodSmooth=void 0;class ol extends mi{constructor(t,e,i,n){super(t,e,i,n)}}ol.prototype.ValueTypeName="color";class ll extends mi{constructor(t,e,i,n){super(t,e,i,n)}}ll.prototype.ValueTypeName="number";class hl extends Rn{constructor(t,e,i,n){super(t,e,i,n)}interpolate_(t,e,i,n){let s=this.resultBuffer,r=this.sampleValues,a=this.valueSize,o=(i-e)/(n-e),l=t*a;for(let h=l+a;l!==h;l+=4)ae.slerpFlat(s,0,r,l-a,r,l,o);return s}}class Xr extends mi{constructor(t,e,i,n){super(t,e,i,n)}InterpolantFactoryMethodLinear(t){return new hl(this.times,this.values,this.getValueSize(),t)}}Xr.prototype.ValueTypeName="quaternion";Xr.prototype.InterpolantFactoryMethodSmooth=void 0;class Pn extends mi{constructor(t,e,i){super(t,e,i)}}Pn.prototype.ValueTypeName="string";Pn.prototype.ValueBufferType=Array;Pn.prototype.DefaultInterpolation=2300;Pn.prototype.InterpolantFactoryMethodLinear=void 0;Pn.prototype.InterpolantFactoryMethodSmooth=void 0;class cl extends mi{constructor(t,e,i,n){super(t,e,i,n)}}cl.prototype.ValueTypeName="vector";class ul{constructor(t,e,i){let n=this,s=!1,r=0,a=0,o=void 0,l=[];this.onStart=void 0,this.onLoad=t,this.onProgress=e,this.onError=i,this._abortController=null,this.itemStart=function(h){if(a++,s===!1){if(n.onStart!==void 0)n.onStart(h,r,a)}s=!0},this.itemEnd=function(h){if(r++,n.onProgress!==void 0)n.onProgress(h,r,a);if(r===a){if(s=!1,n.onLoad!==void 0)n.onLoad()}},this.itemError=function(h){if(n.onError!==void 0)n.onError(h)},this.resolveURL=function(h){if(h=h.normalize("NFC"),o)return o(h);return h},this.setURLModifier=function(h){return o=h,this},this.addHandler=function(h,u){return l.push(h,u),this},this.removeHandler=function(h){let u=l.indexOf(h);if(u!==-1)l.splice(u,2);return this},this.getHandler=function(h){for(let u=0,d=l.length;u<d;u+=2){let c=l[u],p=l[u+1];if(c.global)c.lastIndex=0;if(c.test(h))return p}return null},this.abort=function(){return this.abortController.abort(),this._abortController=null,this}}get abortController(){if(!this._abortController)this._abortController=new AbortController;return this._abortController}}var Mu=new ul;class dl{constructor(t){if(this.manager=t!==void 0?t:Mu,this.crossOrigin="anonymous",this.withCredentials=!1,this.path="",this.resourcePath="",this.requestHeader={},typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("observe",{detail:this}))}load(){}loadAsync(t,e){let i=this;return new Promise(function(n,s){i.load(t,n,e,s)})}parse(){}setCrossOrigin(t){return this.crossOrigin=t,this}setWithCredentials(t){return this.withCredentials=t,this}setPath(t){return this.path=t,this}setResourcePath(t){return this.resourcePath=t,this}setRequestHeader(t){return this.requestHeader=t,this}abort(){return this}}dl.DEFAULT_MATERIAL_NAME="__DEFAULT";var mr=new w,gr=new ae,Ti=new w;class qr extends $e{constructor(){super();this.isCamera=!0,this.type="Camera",this.matrixWorldInverse=new Ut,this.projectionMatrix=new Ut,this.projectionMatrixInverse=new Ut,this.coordinateSystem=2000,this._reversedDepth=!1}get reversedDepth(){return this._reversedDepth}copy(t,e){return super.copy(t,e),this.matrixWorldInverse.copy(t.matrixWorldInverse),this.projectionMatrix.copy(t.projectionMatrix),this.projectionMatrixInverse.copy(t.projectionMatrixInverse),this.coordinateSystem=t.coordinateSystem,this}getWorldDirection(t){return super.getWorldDirection(t).negate()}updateMatrixWorld(t){if(super.updateMatrixWorld(t),this.matrixWorld.decompose(mr,gr,Ti),Ti.x===1&&Ti.y===1&&Ti.z===1)this.matrixWorldInverse.copy(this.matrixWorld).invert();else this.matrixWorldInverse.compose(mr,gr,Ti.set(1,1,1)).invert()}updateWorldMatrix(t,e,i=!1){if(super.updateWorldMatrix(t,e,i),this.matrixWorld.decompose(mr,gr,Ti),Ti.x===1&&Ti.y===1&&Ti.z===1)this.matrixWorldInverse.copy(this.matrixWorld).invert();else this.matrixWorldInverse.compose(mr,gr,Ti.set(1,1,1)).invert()}clone(){return new this.constructor().copy(this)}}var en=new w,xc=new Ft,_c=new Ft;class Ze extends qr{constructor(t=50,e=1,i=0.1,n=2000){super();this.isPerspectiveCamera=!0,this.type="PerspectiveCamera",this.fov=t,this.zoom=1,this.near=i,this.far=n,this.focus=10,this.aspect=e,this.view=null,this.filmGauge=35,this.filmOffset=0,this.updateProjectionMatrix()}copy(t,e){return super.copy(t,e),this.fov=t.fov,this.zoom=t.zoom,this.near=t.near,this.far=t.far,this.focus=t.focus,this.aspect=t.aspect,this.view=t.view===null?null:Object.assign({},t.view),this.filmGauge=t.filmGauge,this.filmOffset=t.filmOffset,this}setFocalLength(t){let e=0.5*this.getFilmHeight()/t;this.fov=xr*2*Math.atan(e),this.updateProjectionMatrix()}getFocalLength(){let t=Math.tan(ya*0.5*this.fov);return 0.5*this.getFilmHeight()/t}getEffectiveFOV(){return xr*2*Math.atan(Math.tan(ya*0.5*this.fov)/this.zoom)}getFilmWidth(){return this.filmGauge*Math.min(this.aspect,1)}getFilmHeight(){return this.filmGauge/Math.max(this.aspect,1)}getViewBounds(t,e,i){en.set(-1,-1,0.5).applyMatrix4(this.projectionMatrixInverse),e.set(en.x,en.y).multiplyScalar(-t/en.z),en.set(1,1,0.5).applyMatrix4(this.projectionMatrixInverse),i.set(en.x,en.y).multiplyScalar(-t/en.z)}getViewSize(t,e){return this.getViewBounds(t,xc,_c),e.subVectors(_c,xc)}setViewOffset(t,e,i,n,s,r){if(this.aspect=t/e,this.view===null)this.view={enabled:!0,fullWidth:1,fullHeight:1,offsetX:0,offsetY:0,width:1,height:1};this.view.enabled=!0,this.view.fullWidth=t,this.view.fullHeight=e,this.view.offsetX=i,this.view.offsetY=n,this.view.width=s,this.view.height=r,this.updateProjectionMatrix()}clearViewOffset(){if(this.view!==null)this.view.enabled=!1;this.updateProjectionMatrix()}updateProjectionMatrix(){let t=this.near,e=t*Math.tan(ya*0.5*this.fov)/this.zoom,i=2*e,n=this.aspect*i,s=-0.5*n,r=this.view;if(this.view!==null&&this.view.enabled){let{fullWidth:o,fullHeight:l}=r;s+=r.offsetX*n/o,e-=r.offsetY*i/l,n*=r.width/o,i*=r.height/l}let a=this.filmOffset;if(a!==0)s+=t*a/this.getFilmWidth();this.projectionMatrix.makePerspective(s,s+n,e,e-i,t,this.far,this.coordinateSystem,this.reversedDepth),this.projectionMatrixInverse.copy(this.projectionMatrix).invert()}toJSON(t){let e=super.toJSON(t);if(e.object.fov=this.fov,e.object.zoom=this.zoom,e.object.near=this.near,e.object.far=this.far,e.object.focus=this.focus,e.object.aspect=this.aspect,this.view!==null)e.object.view=Object.assign({},this.view);return e.object.filmGauge=this.filmGauge,e.object.filmOffset=this.filmOffset,e}}class Yr extends qr{constructor(t=-1,e=1,i=1,n=-1,s=0.1,r=2000){super();this.isOrthographicCamera=!0,this.type="OrthographicCamera",this.zoom=1,this.view=null,this.left=t,this.right=e,this.top=i,this.bottom=n,this.near=s,this.far=r,this.updateProjectionMatrix()}copy(t,e){return super.copy(t,e),this.left=t.left,this.right=t.right,this.top=t.top,this.bottom=t.bottom,this.near=t.near,this.far=t.far,this.zoom=t.zoom,this.view=t.view===null?null:Object.assign({},t.view),this}setViewOffset(t,e,i,n,s,r){if(this.view===null)this.view={enabled:!0,fullWidth:1,fullHeight:1,offsetX:0,offsetY:0,width:1,height:1};this.view.enabled=!0,this.view.fullWidth=t,this.view.fullHeight=e,this.view.offsetX=i,this.view.offsetY=n,this.view.width=s,this.view.height=r,this.updateProjectionMatrix()}clearViewOffset(){if(this.view!==null)this.view.enabled=!1;this.updateProjectionMatrix()}updateProjectionMatrix(){let t=(this.right-this.left)/(2*this.zoom),e=(this.top-this.bottom)/(2*this.zoom),i=(this.right+this.left)/2,n=(this.top+this.bottom)/2,s=i-t,r=i+t,a=n+e,o=n-e;if(this.view!==null&&this.view.enabled){let l=(this.right-this.left)/this.view.fullWidth/this.zoom,h=(this.top-this.bottom)/this.view.fullHeight/this.zoom;s+=l*this.view.offsetX,r=s+l*this.view.width,a-=h*this.view.offsetY,o=a-h*this.view.height}this.projectionMatrix.makeOrthographic(s,r,a,o,this.near,this.far,this.coordinateSystem,this.reversedDepth),this.projectionMatrixInverse.copy(this.projectionMatrix).invert()}toJSON(t){let e=super.toJSON(t);if(e.object.zoom=this.zoom,e.object.left=this.left,e.object.right=this.right,e.object.top=this.top,e.object.bottom=this.bottom,e.object.near=this.near,e.object.far=this.far,this.view!==null)e.object.view=Object.assign({},this.view);return e}}var qn=-90,Yn=1;class fl extends $e{constructor(t,e,i){super();this.type="CubeCamera",this.renderTarget=i,this.coordinateSystem=null,this.activeMipmapLevel=0;let n=new Ze(qn,Yn,t,e);n.layers=this.layers,this.add(n);let s=new Ze(qn,Yn,t,e);s.layers=this.layers,this.add(s);let r=new Ze(qn,Yn,t,e);r.layers=this.layers,this.add(r);let a=new Ze(qn,Yn,t,e);a.layers=this.layers,this.add(a);let o=new Ze(qn,Yn,t,e);o.layers=this.layers,this.add(o);let l=new Ze(qn,Yn,t,e);l.layers=this.layers,this.add(l)}updateCoordinateSystem(){let t=this.coordinateSystem,e=this.children.concat(),[i,n,s,r,a,o]=e;for(let l of e)this.remove(l);if(t===2000)i.up.set(0,1,0),i.lookAt(1,0,0),n.up.set(0,1,0),n.lookAt(-1,0,0),s.up.set(0,0,-1),s.lookAt(0,1,0),r.up.set(0,0,1),r.lookAt(0,-1,0),a.up.set(0,1,0),a.lookAt(0,0,1),o.up.set(0,1,0),o.lookAt(0,0,-1);else if(t===2001)i.up.set(0,-1,0),i.lookAt(-1,0,0),n.up.set(0,-1,0),n.lookAt(1,0,0),s.up.set(0,0,1),s.lookAt(0,1,0),r.up.set(0,0,-1),r.lookAt(0,-1,0),a.up.set(0,-1,0),a.lookAt(0,0,1),o.up.set(0,-1,0),o.lookAt(0,0,-1);else throw Error("THREE.CubeCamera.updateCoordinateSystem(): Invalid coordinate system: "+t);for(let l of e)this.add(l),l.updateMatrixWorld()}update(t,e){if(this.parent===null)this.updateMatrixWorld();let{renderTarget:i,activeMipmapLevel:n}=this;if(this.coordinateSystem!==t.coordinateSystem)this.coordinateSystem=t.coordinateSystem,this.updateCoordinateSystem();let[s,r,a,o,l,h]=this.children,u=t.getRenderTarget(),d=t.getActiveCubeFace(),c=t.getActiveMipmapLevel(),p=t.xr.enabled;t.xr.enabled=!1;let y=i.texture.generateMipmaps;i.texture.generateMipmaps=!1;let M=!1;if(t.isWebGLRenderer===!0)M=t.state.buffers.depth.getReversed();else M=t.reversedDepthBuffer;if(t.setRenderTarget(i,0,n),M&&t.autoClear===!1)t.clearDepth();if(t.render(e,s),t.setRenderTarget(i,1,n),M&&t.autoClear===!1)t.clearDepth();if(t.render(e,r),t.setRenderTarget(i,2,n),M&&t.autoClear===!1)t.clearDepth();if(t.render(e,a),t.setRenderTarget(i,3,n),M&&t.autoClear===!1)t.clearDepth();if(t.render(e,o),t.setRenderTarget(i,4,n),M&&t.autoClear===!1)t.clearDepth();if(t.render(e,l),i.texture.generateMipmaps=y,t.setRenderTarget(i,5,n),M&&t.autoClear===!1)t.clearDepth();t.render(e,h),t.setRenderTarget(u,d,c),t.xr.enabled=p,i.texture.needsPMREMUpdate=!0}}class pl extends Ze{constructor(t=[]){super();this.isArrayCamera=!0,this.isMultiViewCamera=!1,this.cameras=t}}var ml="\\[\\]\\.:\\/",dp=new RegExp("["+ml+"]","g"),gl="[^"+ml+"]",fp="[^"+ml.replace("\\.","")+"]",pp=/((?:WC+[\/:])*)/.source.replace("WC",gl),mp=/(WCOD+)?/.source.replace("WCOD",fp),gp=/(?:\.(WC+)(?:\[(.+)\])?)?/.source.replace("WC",gl),xp=/\.(WC+)(?:\[(.+)\])?/.source.replace("WC",gl),_p=new RegExp("^"+pp+mp+gp+xp+"$"),yp=["material","materials","bones","map"];class wu{constructor(t,e,i){let n=i||re.parseTrackName(e);this._targetGroup=t,this._bindings=t.subscribe_(e,n)}getValue(t,e){this.bind();let i=this._targetGroup.nCachedObjects_,n=this._bindings[i];if(n!==void 0)n.getValue(t,e)}setValue(t,e){let i=this._bindings;for(let n=this._targetGroup.nCachedObjects_,s=i.length;n!==s;++n)i[n].setValue(t,e)}bind(){let t=this._bindings;for(let e=this._targetGroup.nCachedObjects_,i=t.length;e!==i;++e)t[e].bind()}unbind(){let t=this._bindings;for(let e=this._targetGroup.nCachedObjects_,i=t.length;e!==i;++e)t[e].unbind()}}class re{constructor(t,e,i){this.path=e,this.parsedPath=i||re.parseTrackName(e),this.node=re.findNode(t,this.parsedPath.nodeName),this.rootNode=t,this.getValue=this._getValue_unbound,this.setValue=this._setValue_unbound}static create(t,e,i){if(!(t&&t.isAnimationObjectGroup))return new re(t,e,i);else return new re.Composite(t,e,i)}static sanitizeNodeName(t){return t.replace(/\s/g,"_").replace(dp,"")}static parseTrackName(t){let e=_p.exec(t);if(e===null)throw Error("THREE.PropertyBinding: Cannot parse trackName: "+t);let i={nodeName:e[2],objectName:e[3],objectIndex:e[4],propertyName:e[5],propertyIndex:e[6]},n=i.nodeName&&i.nodeName.lastIndexOf(".");if(n!==void 0&&n!==-1){let s=i.nodeName.substring(n+1);if(yp.indexOf(s)!==-1)i.nodeName=i.nodeName.substring(0,n),i.objectName=s}if(i.propertyName===null||i.propertyName.length===0)throw Error("THREE.PropertyBinding: can not parse propertyName from trackName: "+t);return i}static findNode(t,e){if(e===void 0||e===""||e==="."||e===-1||e===t.name||e===t.uuid)return t;if(t.skeleton){let i=t.skeleton.getBoneByName(e);if(i!==void 0)return i}if(t.children){let i=function(s){for(let r=0;r<s.length;r++){let a=s[r];if(a.name===e||a.uuid===e)return a;let o=i(a.children);if(o)return o}return null},n=i(t.children);if(n)return n}return null}_getValue_unavailable(){}_setValue_unavailable(){}_getValue_direct(t,e){t[e]=this.targetObject[this.propertyName]}_getValue_array(t,e){let i=this.resolvedProperty;for(let n=0,s=i.length;n!==s;++n)t[e++]=i[n]}_getValue_arrayElement(t,e){t[e]=this.resolvedProperty[this.propertyIndex]}_getValue_toArray(t,e){this.resolvedProperty.toArray(t,e)}_setValue_direct(t,e){this.targetObject[this.propertyName]=t[e]}_setValue_direct_setNeedsUpdate(t,e){this.targetObject[this.propertyName]=t[e],this.targetObject.needsUpdate=!0}_setValue_direct_setMatrixWorldNeedsUpdate(t,e){this.targetObject[this.propertyName]=t[e],this.targetObject.matrixWorldNeedsUpdate=!0}_setValue_array(t,e){let i=this.resolvedProperty;for(let n=0,s=i.length;n!==s;++n)i[n]=t[e++]}_setValue_array_setNeedsUpdate(t,e){let i=this.resolvedProperty;for(let n=0,s=i.length;n!==s;++n)i[n]=t[e++];this.targetObject.needsUpdate=!0}_setValue_array_setMatrixWorldNeedsUpdate(t,e){let i=this.resolvedProperty;for(let n=0,s=i.length;n!==s;++n)i[n]=t[e++];this.targetObject.matrixWorldNeedsUpdate=!0}_setValue_arrayElement(t,e){this.resolvedProperty[this.propertyIndex]=t[e]}_setValue_arrayElement_setNeedsUpdate(t,e){this.resolvedProperty[this.propertyIndex]=t[e],this.targetObject.needsUpdate=!0}_setValue_arrayElement_setMatrixWorldNeedsUpdate(t,e){this.resolvedProperty[this.propertyIndex]=t[e],this.targetObject.matrixWorldNeedsUpdate=!0}_setValue_fromArray(t,e){this.resolvedProperty.fromArray(t,e)}_setValue_fromArray_setNeedsUpdate(t,e){this.resolvedProperty.fromArray(t,e),this.targetObject.needsUpdate=!0}_setValue_fromArray_setMatrixWorldNeedsUpdate(t,e){this.resolvedProperty.fromArray(t,e),this.targetObject.matrixWorldNeedsUpdate=!0}_getValue_unbound(t,e){this.bind(),this.getValue(t,e)}_setValue_unbound(t,e){this.bind(),this.setValue(t,e)}bind(){let t=this.node,e=this.parsedPath,{objectName:i,propertyName:n,propertyIndex:s}=e;if(!t)t=re.findNode(this.rootNode,e.nodeName),this.node=t;if(this.getValue=this._getValue_unavailable,this.setValue=this._setValue_unavailable,!t){Pt("PropertyBinding: No target node found for track: "+this.path+".");return}if(i){let l=e.objectIndex;switch(i){case"materials":if(!t.material){Dt("PropertyBinding: Can not bind to material as node does not have a material.",this);return}if(!t.material.materials){Dt("PropertyBinding: Can not bind to material.materials as node.material does not have a materials array.",this);return}t=t.material.materials;break;case"bones":if(!t.skeleton){Dt("PropertyBinding: Can not bind to bones as node does not have a skeleton.",this);return}t=t.skeleton.bones;for(let h=0;h<t.length;h++)if(t[h].name===l){l=h;break}break;case"map":if("map"in t){t=t.map;break}if(!t.material){Dt("PropertyBinding: Can not bind to material as node does not have a material.",this);return}if(!t.material.map){Dt("PropertyBinding: Can not bind to material.map as node.material does not have a map.",this);return}t=t.material.map;break;default:if(t[i]===void 0){Dt("PropertyBinding: Can not bind to objectName of node undefined.",this);return}t=t[i]}if(l!==void 0){if(t[l]===void 0){Dt("PropertyBinding: Trying to bind to objectIndex of objectName, but is undefined.",this,t);return}t=t[l]}}let r=t[n];if(r===void 0){let l=e.nodeName;Dt("PropertyBinding: Trying to update property for track: "+l+"."+n+" but it wasn't found.",t);return}let a=this.Versioning.None;if(this.targetObject=t,t.isMaterial===!0)a=this.Versioning.NeedsUpdate;else if(t.isObject3D===!0)a=this.Versioning.MatrixWorldNeedsUpdate;let o=this.BindingType.Direct;if(s!==void 0){if(n==="morphTargetInfluences"){if(!t.geometry){Dt("PropertyBinding: Can not bind to morphTargetInfluences because node does not have a geometry.",this);return}if(!t.geometry.morphAttributes){Dt("PropertyBinding: Can not bind to morphTargetInfluences because node does not have a geometry.morphAttributes.",this);return}if(t.morphTargetDictionary[s]!==void 0)s=t.morphTargetDictionary[s]}o=this.BindingType.ArrayElement,this.resolvedProperty=r,this.propertyIndex=s}else if(r.fromArray!==void 0&&r.toArray!==void 0)o=this.BindingType.HasFromToArray,this.resolvedProperty=r;else if(Array.isArray(r))o=this.BindingType.EntireArray,this.resolvedProperty=r;else this.propertyName=n;this.getValue=this.GetterByBindingType[o],this.setValue=this.SetterByBindingTypeAndVersioning[o][a]}unbind(){this.node=null,this.getValue=this._getValue_unbound,this.setValue=this._setValue_unbound}}re.Composite=wu;re.prototype.BindingType={Direct:0,EntireArray:1,ArrayElement:2,HasFromToArray:3};re.prototype.Versioning={None:0,NeedsUpdate:1,MatrixWorldNeedsUpdate:2};re.prototype.GetterByBindingType=[re.prototype._getValue_direct,re.prototype._getValue_array,re.prototype._getValue_arrayElement,re.prototype._getValue_toArray];re.prototype.SetterByBindingTypeAndVersioning=[[re.prototype._setValue_direct,re.prototype._setValue_direct_setNeedsUpdate,re.prototype._setValue_direct_setMatrixWorldNeedsUpdate],[re.prototype._setValue_array,re.prototype._setValue_array_setNeedsUpdate,re.prototype._setValue_array_setMatrixWorldNeedsUpdate],[re.prototype._setValue_arrayElement,re.prototype._setValue_arrayElement_setNeedsUpdate,re.prototype._setValue_arrayElement_setMatrixWorldNeedsUpdate],[re.prototype._setValue_fromArray,re.prototype._setValue_fromArray_setNeedsUpdate,re.prototype._setValue_fromArray_setMatrixWorldNeedsUpdate]];var X1=new Float32Array(1);class xl{static{xl.prototype.isMatrix2=!0}constructor(t,e,i,n){if(this.elements=[1,0,0,1],t!==void 0)this.set(t,e,i,n)}identity(){return this.set(1,0,0,1),this}fromArray(t,e=0){for(let i=0;i<4;i++)this.elements[i]=t[i+e];return this}set(t,e,i,n){let s=this.elements;return s[0]=t,s[2]=e,s[1]=i,s[3]=n,this}}function _l(t,e,i,n){let s=vp(n);switch(i){case 1021:return t*e;case 1028:return t*e/s.components*s.byteLength;case 1029:return t*e/s.components*s.byteLength;case 1030:return t*e*2/s.components*s.byteLength;case 1031:return t*e*2/s.components*s.byteLength;case 1022:return t*e*3/s.components*s.byteLength;case 1023:return t*e*4/s.components*s.byteLength;case 1033:return t*e*4/s.components*s.byteLength;case 33776:case 33777:return Math.floor((t+3)/4)*Math.floor((e+3)/4)*8;case 33778:case 33779:return Math.floor((t+3)/4)*Math.floor((e+3)/4)*16;case 35841:case 35843:return Math.max(t,16)*Math.max(e,8)/4;case 35840:case 35842:return Math.max(t,8)*Math.max(e,8)/2;case 36196:case 37492:case 37488:case 37489:return Math.floor((t+3)/4)*Math.floor((e+3)/4)*8;case 37496:case 37490:case 37491:return Math.floor((t+3)/4)*Math.floor((e+3)/4)*16;case 37808:return Math.floor((t+3)/4)*Math.floor((e+3)/4)*16;case 37809:return Math.floor((t+4)/5)*Math.floor((e+3)/4)*16;case 37810:return Math.floor((t+4)/5)*Math.floor((e+4)/5)*16;case 37811:return Math.floor((t+5)/6)*Math.floor((e+4)/5)*16;case 37812:return Math.floor((t+5)/6)*Math.floor((e+5)/6)*16;case 37813:return Math.floor((t+7)/8)*Math.floor((e+4)/5)*16;case 37814:return Math.floor((t+7)/8)*Math.floor((e+5)/6)*16;case 37815:return Math.floor((t+7)/8)*Math.floor((e+7)/8)*16;case 37816:return Math.floor((t+9)/10)*Math.floor((e+4)/5)*16;case 37817:return Math.floor((t+9)/10)*Math.floor((e+5)/6)*16;case 37818:return Math.floor((t+9)/10)*Math.floor((e+7)/8)*16;case 37819:return Math.floor((t+9)/10)*Math.floor((e+9)/10)*16;case 37820:return Math.floor((t+11)/12)*Math.floor((e+9)/10)*16;case 37821:return Math.floor((t+11)/12)*Math.floor((e+11)/12)*16;case 36492:case 36494:case 36495:return Math.ceil(t/4)*Math.ceil(e/4)*16;case 36283:case 36284:return Math.ceil(t/4)*Math.ceil(e/4)*8;case 36285:case 36286:return Math.ceil(t/4)*Math.ceil(e/4)*16}throw Error(`Unable to determine texture byte length for ${i} format.`)}function vp(t){switch(t){case 1009:case 1010:return{byteLength:1,components:1};case 1012:case 1011:case 1016:return{byteLength:2,components:1};case 1017:case 1018:return{byteLength:2,components:4};case 1014:case 1013:case 1015:return{byteLength:4,components:1};case 35902:case 35899:return{byteLength:4,components:3}}throw Error(`THREE.TextureUtils: Unknown texture type ${t}.`)}if(typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("register",{detail:{revision:"185"}}));if(typeof window<"u")if(window.__THREE__)Pt("WARNING: Multiple instances of Three.js being imported.");else window.__THREE__="185";function Yu(){let t=null,e=!1,i=null,n=null;function s(r,a){i(r,a),n=t.requestAnimationFrame(s)}return{start:function(){if(e===!0)return;if(i===null)return;if(t===null)return;n=t.requestAnimationFrame(s),e=!0},stop:function(){if(t!==null)t.cancelAnimationFrame(n);e=!1},setAnimationLoop:function(r){i=r},setContext:function(r){t=r}}}function bp(t){let e=new WeakMap;function i(o,l){let{array:h,usage:u}=o,d=h.byteLength,c=t.createBuffer();t.bindBuffer(l,c),t.bufferData(l,h,u),o.onUploadCallback();let p;if(h instanceof Float32Array)p=t.FLOAT;else if(typeof Float16Array<"u"&&h instanceof Float16Array)p=t.HALF_FLOAT;else if(h instanceof Uint16Array)if(o.isFloat16BufferAttribute)p=t.HALF_FLOAT;else p=t.UNSIGNED_SHORT;else if(h instanceof Int16Array)p=t.SHORT;else if(h instanceof Uint32Array)p=t.UNSIGNED_INT;else if(h instanceof Int32Array)p=t.INT;else if(h instanceof Int8Array)p=t.BYTE;else if(h instanceof Uint8Array)p=t.UNSIGNED_BYTE;else if(h instanceof Uint8ClampedArray)p=t.UNSIGNED_BYTE;else throw Error("THREE.WebGLAttributes: Unsupported buffer data format: "+h);return{buffer:c,type:p,bytesPerElement:h.BYTES_PER_ELEMENT,version:o.version,size:d}}function n(o,l,h){let{array:u,updateRanges:d}=l;if(t.bindBuffer(h,o),d.length===0)t.bufferSubData(h,0,u);else{d.sort((p,y)=>p.start-y.start);let c=0;for(let p=1;p<d.length;p++){let y=d[c],M=d[p];if(M.start<=y.start+y.count+1)y.count=Math.max(y.count,M.start+M.count-y.start);else++c,d[c]=M}d.length=c+1;for(let p=0,y=d.length;p<y;p++){let M=d[p];t.bufferSubData(h,M.start*u.BYTES_PER_ELEMENT,u,M.start,M.count)}l.clearUpdateRanges()}l.onUploadCallback()}function s(o){if(o.isInterleavedBufferAttribute)o=o.data;return e.get(o)}function r(o){if(o.isInterleavedBufferAttribute)o=o.data;let l=e.get(o);if(l)t.deleteBuffer(l.buffer),e.delete(o)}function a(o,l){if(o.isInterleavedBufferAttribute)o=o.data;if(o.isGLBufferAttribute){let u=e.get(o);if(!u||u.version<o.version)e.set(o,{buffer:o.buffer,type:o.type,bytesPerElement:o.elementSize,version:o.version});return}let h=e.get(o);if(h===void 0)e.set(o,i(o,l));else if(h.version<o.version){if(h.size!==o.array.byteLength)throw Error("THREE.WebGLAttributes: The size of the buffer attribute's array buffer does not match the original size. Resizing buffer attributes is not supported.");n(h.buffer,o,l),h.version=o.version}}return{get:s,remove:r,update:a}}var Sp=`#ifdef USE_ALPHAHASH
	if ( diffuseColor.a < getAlphaHashThreshold( vPosition ) ) discard;
#endif`,Mp=`#ifdef USE_ALPHAHASH
	const float ALPHA_HASH_SCALE = 0.05;
	float hash2D( vec2 value ) {
		return fract( 1.0e4 * sin( 17.0 * value.x + 0.1 * value.y ) * ( 0.1 + abs( sin( 13.0 * value.y + value.x ) ) ) );
	}
	float hash3D( vec3 value ) {
		return hash2D( vec2( hash2D( value.xy ), value.z ) );
	}
	float getAlphaHashThreshold( vec3 position ) {
		float maxDeriv = max(
			length( dFdx( position.xyz ) ),
			length( dFdy( position.xyz ) )
		);
		float pixScale = 1.0 / ( ALPHA_HASH_SCALE * maxDeriv );
		vec2 pixScales = vec2(
			exp2( floor( log2( pixScale ) ) ),
			exp2( ceil( log2( pixScale ) ) )
		);
		vec2 alpha = vec2(
			hash3D( floor( pixScales.x * position.xyz ) ),
			hash3D( floor( pixScales.y * position.xyz ) )
		);
		float lerpFactor = fract( log2( pixScale ) );
		float x = ( 1.0 - lerpFactor ) * alpha.x + lerpFactor * alpha.y;
		float a = min( lerpFactor, 1.0 - lerpFactor );
		vec3 cases = vec3(
			x * x / ( 2.0 * a * ( 1.0 - a ) ),
			( x - 0.5 * a ) / ( 1.0 - a ),
			1.0 - ( ( 1.0 - x ) * ( 1.0 - x ) / ( 2.0 * a * ( 1.0 - a ) ) )
		);
		float threshold = ( x < ( 1.0 - a ) )
			? ( ( x < a ) ? cases.x : cases.y )
			: cases.z;
		return clamp( threshold , 1.0e-6, 1.0 );
	}
#endif`,wp=`#ifdef USE_ALPHAMAP
	diffuseColor.a *= texture2D( alphaMap, vAlphaMapUv ).g;
#endif`,Ep=`#ifdef USE_ALPHAMAP
	uniform sampler2D alphaMap;
#endif`,Tp=`#ifdef USE_ALPHATEST
	#ifdef ALPHA_TO_COVERAGE
	diffuseColor.a = smoothstep( alphaTest, alphaTest + fwidth( diffuseColor.a ), diffuseColor.a );
	if ( diffuseColor.a == 0.0 ) discard;
	#else
	if ( diffuseColor.a < alphaTest ) discard;
	#endif
#endif`,Ap=`#ifdef USE_ALPHATEST
	uniform float alphaTest;
#endif`,Rp=`#ifdef USE_AOMAP
	float ambientOcclusion = ( texture2D( aoMap, vAoMapUv ).r - 1.0 ) * aoMapIntensity + 1.0;
	reflectedLight.indirectDiffuse *= ambientOcclusion;
	#if defined( USE_CLEARCOAT ) 
		clearcoatSpecularIndirect *= ambientOcclusion;
	#endif
	#if defined( USE_SHEEN ) 
		sheenSpecularIndirect *= ambientOcclusion;
	#endif
	#if defined( USE_ENVMAP ) && defined( STANDARD )
		float dotNV = saturate( dot( geometryNormal, geometryViewDir ) );
		reflectedLight.indirectSpecular *= computeSpecularOcclusion( dotNV, ambientOcclusion, material.roughness );
	#endif
#endif`,Cp=`#ifdef USE_AOMAP
	uniform sampler2D aoMap;
	uniform float aoMapIntensity;
#endif`,Pp=`#ifdef USE_BATCHING
	#if ! defined( GL_ANGLE_multi_draw )
	#define gl_DrawID _gl_DrawID
	uniform int _gl_DrawID;
	#endif
	uniform highp sampler2D batchingTexture;
	uniform highp usampler2D batchingIdTexture;
	mat4 getBatchingMatrix( const in float i ) {
		int size = textureSize( batchingTexture, 0 ).x;
		int j = int( i ) * 4;
		int x = j % size;
		int y = j / size;
		vec4 v1 = texelFetch( batchingTexture, ivec2( x, y ), 0 );
		vec4 v2 = texelFetch( batchingTexture, ivec2( x + 1, y ), 0 );
		vec4 v3 = texelFetch( batchingTexture, ivec2( x + 2, y ), 0 );
		vec4 v4 = texelFetch( batchingTexture, ivec2( x + 3, y ), 0 );
		return mat4( v1, v2, v3, v4 );
	}
	float getIndirectIndex( const in int i ) {
		int size = textureSize( batchingIdTexture, 0 ).x;
		int x = i % size;
		int y = i / size;
		return float( texelFetch( batchingIdTexture, ivec2( x, y ), 0 ).r );
	}
#endif
#ifdef USE_BATCHING_COLOR
	uniform sampler2D batchingColorTexture;
	vec4 getBatchingColor( const in float i ) {
		int size = textureSize( batchingColorTexture, 0 ).x;
		int j = int( i );
		int x = j % size;
		int y = j / size;
		return texelFetch( batchingColorTexture, ivec2( x, y ), 0 );
	}
#endif`,Ip=`#ifdef USE_BATCHING
	mat4 batchingMatrix = getBatchingMatrix( getIndirectIndex( gl_DrawID ) );
#endif`,Lp=`vec3 transformed = vec3( position );
#ifdef USE_ALPHAHASH
	vPosition = vec3( position );
#endif`,Np=`vec3 objectNormal = vec3( normal );
#ifdef USE_TANGENT
	vec3 objectTangent = vec3( tangent.xyz );
#endif`,Dp=`float G_BlinnPhong_Implicit( ) {
	return 0.25;
}
float D_BlinnPhong( const in float shininess, const in float dotNH ) {
	return RECIPROCAL_PI * ( shininess * 0.5 + 1.0 ) * pow( dotNH, shininess );
}
vec3 BRDF_BlinnPhong( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in vec3 specularColor, const in float shininess ) {
	vec3 halfDir = normalize( lightDir + viewDir );
	float dotNH = saturate( dot( normal, halfDir ) );
	float dotVH = saturate( dot( viewDir, halfDir ) );
	vec3 F = F_Schlick( specularColor, 1.0, dotVH );
	float G = G_BlinnPhong_Implicit( );
	float D = D_BlinnPhong( shininess, dotNH );
	return F * ( G * D );
} // validated`,Up=`#ifdef USE_IRIDESCENCE
	const mat3 XYZ_TO_REC709 = mat3(
		 3.2404542, -0.9692660,  0.0556434,
		-1.5371385,  1.8760108, -0.2040259,
		-0.4985314,  0.0415560,  1.0572252
	);
	vec3 Fresnel0ToIor( vec3 fresnel0 ) {
		vec3 sqrtF0 = sqrt( fresnel0 );
		return ( vec3( 1.0 ) + sqrtF0 ) / ( vec3( 1.0 ) - sqrtF0 );
	}
	vec3 IorToFresnel0( vec3 transmittedIor, float incidentIor ) {
		return pow2( ( transmittedIor - vec3( incidentIor ) ) / ( transmittedIor + vec3( incidentIor ) ) );
	}
	float IorToFresnel0( float transmittedIor, float incidentIor ) {
		return pow2( ( transmittedIor - incidentIor ) / ( transmittedIor + incidentIor ));
	}
	vec3 evalSensitivity( float OPD, vec3 shift ) {
		float phase = 2.0 * PI * OPD * 1.0e-9;
		vec3 val = vec3( 5.4856e-13, 4.4201e-13, 5.2481e-13 );
		vec3 pos = vec3( 1.6810e+06, 1.7953e+06, 2.2084e+06 );
		vec3 var = vec3( 4.3278e+09, 9.3046e+09, 6.6121e+09 );
		vec3 xyz = val * sqrt( 2.0 * PI * var ) * cos( pos * phase + shift ) * exp( - pow2( phase ) * var );
		xyz.x += 9.7470e-14 * sqrt( 2.0 * PI * 4.5282e+09 ) * cos( 2.2399e+06 * phase + shift[ 0 ] ) * exp( - 4.5282e+09 * pow2( phase ) );
		xyz /= 1.0685e-7;
		vec3 rgb = XYZ_TO_REC709 * xyz;
		return rgb;
	}
	vec3 evalIridescence( float outsideIOR, float eta2, float cosTheta1, float thinFilmThickness, vec3 baseF0 ) {
		vec3 I;
		float iridescenceIOR = mix( outsideIOR, eta2, smoothstep( 0.0, 0.03, thinFilmThickness ) );
		float sinTheta2Sq = pow2( outsideIOR / iridescenceIOR ) * ( 1.0 - pow2( cosTheta1 ) );
		float cosTheta2Sq = 1.0 - sinTheta2Sq;
		if ( cosTheta2Sq < 0.0 ) {
			return vec3( 1.0 );
		}
		float cosTheta2 = sqrt( cosTheta2Sq );
		float R0 = IorToFresnel0( iridescenceIOR, outsideIOR );
		float R12 = F_Schlick( R0, 1.0, cosTheta1 );
		float T121 = 1.0 - R12;
		float phi12 = 0.0;
		if ( iridescenceIOR < outsideIOR ) phi12 = PI;
		float phi21 = PI - phi12;
		vec3 baseIOR = Fresnel0ToIor( clamp( baseF0, 0.0, 0.9999 ) );		vec3 R1 = IorToFresnel0( baseIOR, iridescenceIOR );
		vec3 R23 = F_Schlick( R1, 1.0, cosTheta2 );
		vec3 phi23 = vec3( 0.0 );
		if ( baseIOR[ 0 ] < iridescenceIOR ) phi23[ 0 ] = PI;
		if ( baseIOR[ 1 ] < iridescenceIOR ) phi23[ 1 ] = PI;
		if ( baseIOR[ 2 ] < iridescenceIOR ) phi23[ 2 ] = PI;
		float OPD = 2.0 * iridescenceIOR * thinFilmThickness * cosTheta2;
		vec3 phi = vec3( phi21 ) + phi23;
		vec3 R123 = clamp( R12 * R23, 1e-5, 0.9999 );
		vec3 r123 = sqrt( R123 );
		vec3 Rs = pow2( T121 ) * R23 / ( vec3( 1.0 ) - R123 );
		vec3 C0 = R12 + Rs;
		I = C0;
		vec3 Cm = Rs - T121;
		for ( int m = 1; m <= 2; ++ m ) {
			Cm *= r123;
			vec3 Sm = 2.0 * evalSensitivity( float( m ) * OPD, float( m ) * phi );
			I += Cm * Sm;
		}
		return max( I, vec3( 0.0 ) );
	}
#endif`,Fp=`#ifdef USE_BUMPMAP
	uniform sampler2D bumpMap;
	uniform float bumpScale;
	vec2 dHdxy_fwd() {
		vec2 dSTdx = dFdx( vBumpMapUv );
		vec2 dSTdy = dFdy( vBumpMapUv );
		float Hll = bumpScale * texture2D( bumpMap, vBumpMapUv ).x;
		float dBx = bumpScale * texture2D( bumpMap, vBumpMapUv + dSTdx ).x - Hll;
		float dBy = bumpScale * texture2D( bumpMap, vBumpMapUv + dSTdy ).x - Hll;
		return vec2( dBx, dBy );
	}
	vec3 perturbNormalArb( vec3 surf_pos, vec3 surf_norm, vec2 dHdxy, float faceDirection ) {
		vec3 vSigmaX = normalize( dFdx( surf_pos.xyz ) );
		vec3 vSigmaY = normalize( dFdy( surf_pos.xyz ) );
		vec3 vN = surf_norm;
		vec3 R1 = cross( vSigmaY, vN );
		vec3 R2 = cross( vN, vSigmaX );
		float fDet = dot( vSigmaX, R1 ) * faceDirection;
		vec3 vGrad = sign( fDet ) * ( dHdxy.x * R1 + dHdxy.y * R2 );
		return normalize( abs( fDet ) * surf_norm - vGrad );
	}
#endif`,Op=`#if NUM_CLIPPING_PLANES > 0
	vec4 plane;
	#ifdef ALPHA_TO_COVERAGE
		float distanceToPlane, distanceGradient;
		float clipOpacity = 1.0;
		#pragma unroll_loop_start
		for ( int i = 0; i < UNION_CLIPPING_PLANES; i ++ ) {
			plane = clippingPlanes[ i ];
			distanceToPlane = - dot( vClipPosition, plane.xyz ) + plane.w;
			distanceGradient = fwidth( distanceToPlane ) / 2.0;
			clipOpacity *= smoothstep( - distanceGradient, distanceGradient, distanceToPlane );
			if ( clipOpacity == 0.0 ) discard;
		}
		#pragma unroll_loop_end
		#if UNION_CLIPPING_PLANES < NUM_CLIPPING_PLANES
			float unionClipOpacity = 1.0;
			#pragma unroll_loop_start
			for ( int i = UNION_CLIPPING_PLANES; i < NUM_CLIPPING_PLANES; i ++ ) {
				plane = clippingPlanes[ i ];
				distanceToPlane = - dot( vClipPosition, plane.xyz ) + plane.w;
				distanceGradient = fwidth( distanceToPlane ) / 2.0;
				unionClipOpacity *= 1.0 - smoothstep( - distanceGradient, distanceGradient, distanceToPlane );
			}
			#pragma unroll_loop_end
			clipOpacity *= 1.0 - unionClipOpacity;
		#endif
		diffuseColor.a *= clipOpacity;
		if ( diffuseColor.a == 0.0 ) discard;
	#else
		#pragma unroll_loop_start
		for ( int i = 0; i < UNION_CLIPPING_PLANES; i ++ ) {
			plane = clippingPlanes[ i ];
			if ( dot( vClipPosition, plane.xyz ) > plane.w ) discard;
		}
		#pragma unroll_loop_end
		#if UNION_CLIPPING_PLANES < NUM_CLIPPING_PLANES
			bool clipped = true;
			#pragma unroll_loop_start
			for ( int i = UNION_CLIPPING_PLANES; i < NUM_CLIPPING_PLANES; i ++ ) {
				plane = clippingPlanes[ i ];
				clipped = ( dot( vClipPosition, plane.xyz ) > plane.w ) && clipped;
			}
			#pragma unroll_loop_end
			if ( clipped ) discard;
		#endif
	#endif
#endif`,Bp=`#if NUM_CLIPPING_PLANES > 0
	varying vec3 vClipPosition;
	uniform vec4 clippingPlanes[ NUM_CLIPPING_PLANES ];
#endif`,zp=`#if NUM_CLIPPING_PLANES > 0
	varying vec3 vClipPosition;
#endif`,kp=`#if NUM_CLIPPING_PLANES > 0
	vClipPosition = - mvPosition.xyz;
#endif`,Gp=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA )
	diffuseColor *= vColor;
#endif`,Hp=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA )
	varying vec4 vColor;
#endif`,Vp=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA ) || defined( USE_INSTANCING_COLOR ) || defined( USE_BATCHING_COLOR )
	varying vec4 vColor;
#endif`,Wp=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA ) || defined( USE_INSTANCING_COLOR ) || defined( USE_BATCHING_COLOR )
	vColor = vec4( 1.0 );
#endif
#ifdef USE_COLOR_ALPHA
	vColor *= color;
#elif defined( USE_COLOR )
	vColor.rgb *= color;
#endif
#ifdef USE_INSTANCING_COLOR
	vColor.rgb *= instanceColor.rgb;
#endif
#ifdef USE_BATCHING_COLOR
	vColor *= getBatchingColor( getIndirectIndex( gl_DrawID ) );
#endif`,Xp=`#define PI 3.141592653589793
#define PI2 6.283185307179586
#define PI_HALF 1.5707963267948966
#define RECIPROCAL_PI 0.3183098861837907
#define RECIPROCAL_PI2 0.15915494309189535
#define EPSILON 1e-6
#ifndef saturate
#define saturate( a ) clamp( a, 0.0, 1.0 )
#endif
#define whiteComplement( a ) ( 1.0 - saturate( a ) )
float pow2( const in float x ) { return x*x; }
vec3 pow2( const in vec3 x ) { return x*x; }
float pow3( const in float x ) { return x*x*x; }
float pow4( const in float x ) { float x2 = x*x; return x2*x2; }
float max3( const in vec3 v ) { return max( max( v.x, v.y ), v.z ); }
float average( const in vec3 v ) { return dot( v, vec3( 0.3333333 ) ); }
highp float rand( const in vec2 uv ) {
	const highp float a = 12.9898, b = 78.233, c = 43758.5453;
	highp float dt = dot( uv.xy, vec2( a,b ) ), sn = mod( dt, PI );
	return fract( sin( sn ) * c );
}
#ifdef HIGH_PRECISION
	float precisionSafeLength( vec3 v ) { return length( v ); }
#else
	float precisionSafeLength( vec3 v ) {
		float maxComponent = max3( abs( v ) );
		return length( v / maxComponent ) * maxComponent;
	}
#endif
struct IncidentLight {
	vec3 color;
	vec3 direction;
	bool visible;
};
struct ReflectedLight {
	vec3 directDiffuse;
	vec3 directSpecular;
	vec3 indirectDiffuse;
	vec3 indirectSpecular;
};
#ifdef USE_ALPHAHASH
	varying vec3 vPosition;
#endif
vec3 transformDirection( in vec3 dir, in mat4 matrix ) {
	return normalize( ( matrix * vec4( dir, 0.0 ) ).xyz );
}
#define inverseTransformDirection transformDirectionByInverseViewMatrix
vec3 transformNormalByInverseViewMatrix( in vec3 normal, in mat4 viewMatrix ) {
	return normalize( ( vec4( normal, 0.0 ) * viewMatrix ).xyz );
}
vec3 transformDirectionByInverseViewMatrix( in vec3 dir, in mat4 viewMatrix ) {
	return normalize( ( vec4( dir, 0.0 ) * viewMatrix ).xyz );
}
bool isPerspectiveMatrix( mat4 m ) {
	return m[ 2 ][ 3 ] == - 1.0;
}
vec2 equirectUv( in vec3 dir ) {
	float u = atan( dir.z, dir.x ) * RECIPROCAL_PI2 + 0.5;
	float v = asin( clamp( dir.y, - 1.0, 1.0 ) ) * RECIPROCAL_PI + 0.5;
	return vec2( u, v );
}
vec3 BRDF_Lambert( const in vec3 diffuseColor ) {
	return RECIPROCAL_PI * diffuseColor;
}
vec3 F_Schlick( const in vec3 f0, const in float f90, const in float dotVH ) {
	float fresnel = exp2( ( - 5.55473 * dotVH - 6.98316 ) * dotVH );
	return f0 * ( 1.0 - fresnel ) + ( f90 * fresnel );
}
float F_Schlick( const in float f0, const in float f90, const in float dotVH ) {
	float fresnel = exp2( ( - 5.55473 * dotVH - 6.98316 ) * dotVH );
	return f0 * ( 1.0 - fresnel ) + ( f90 * fresnel );
} // validated`,qp=`#ifdef ENVMAP_TYPE_CUBE_UV
	#define cubeUV_minMipLevel 4.0
	#define cubeUV_minTileSize 16.0
	float getFace( vec3 direction ) {
		vec3 absDirection = abs( direction );
		float face = - 1.0;
		if ( absDirection.x > absDirection.z ) {
			if ( absDirection.x > absDirection.y )
				face = direction.x > 0.0 ? 0.0 : 3.0;
			else
				face = direction.y > 0.0 ? 1.0 : 4.0;
		} else {
			if ( absDirection.z > absDirection.y )
				face = direction.z > 0.0 ? 2.0 : 5.0;
			else
				face = direction.y > 0.0 ? 1.0 : 4.0;
		}
		return face;
	}
	vec2 getUV( vec3 direction, float face ) {
		vec2 uv;
		if ( face == 0.0 ) {
			uv = vec2( direction.z, direction.y ) / abs( direction.x );
		} else if ( face == 1.0 ) {
			uv = vec2( - direction.x, - direction.z ) / abs( direction.y );
		} else if ( face == 2.0 ) {
			uv = vec2( - direction.x, direction.y ) / abs( direction.z );
		} else if ( face == 3.0 ) {
			uv = vec2( - direction.z, direction.y ) / abs( direction.x );
		} else if ( face == 4.0 ) {
			uv = vec2( - direction.x, direction.z ) / abs( direction.y );
		} else {
			uv = vec2( direction.x, direction.y ) / abs( direction.z );
		}
		return 0.5 * ( uv + 1.0 );
	}
	vec3 bilinearCubeUV( sampler2D envMap, vec3 direction, float mipInt ) {
		float face = getFace( direction );
		float filterInt = max( cubeUV_minMipLevel - mipInt, 0.0 );
		mipInt = max( mipInt, cubeUV_minMipLevel );
		float faceSize = exp2( mipInt );
		highp vec2 uv = getUV( direction, face ) * ( faceSize - 2.0 ) + 1.0;
		if ( face > 2.0 ) {
			uv.y += faceSize;
			face -= 3.0;
		}
		uv.x += face * faceSize;
		uv.x += filterInt * 3.0 * cubeUV_minTileSize;
		uv.y += 4.0 * ( exp2( CUBEUV_MAX_MIP ) - faceSize );
		uv.x *= CUBEUV_TEXEL_WIDTH;
		uv.y *= CUBEUV_TEXEL_HEIGHT;
		#ifdef texture2DGradEXT
			return texture2DGradEXT( envMap, uv, vec2( 0.0 ), vec2( 0.0 ) ).rgb;
		#else
			return texture2D( envMap, uv ).rgb;
		#endif
	}
	#define cubeUV_r0 1.0
	#define cubeUV_m0 - 2.0
	#define cubeUV_r1 0.8
	#define cubeUV_m1 - 1.0
	#define cubeUV_r4 0.4
	#define cubeUV_m4 2.0
	#define cubeUV_r5 0.305
	#define cubeUV_m5 3.0
	#define cubeUV_r6 0.21
	#define cubeUV_m6 4.0
	float roughnessToMip( float roughness ) {
		float mip = 0.0;
		if ( roughness >= cubeUV_r1 ) {
			mip = ( cubeUV_r0 - roughness ) * ( cubeUV_m1 - cubeUV_m0 ) / ( cubeUV_r0 - cubeUV_r1 ) + cubeUV_m0;
		} else if ( roughness >= cubeUV_r4 ) {
			mip = ( cubeUV_r1 - roughness ) * ( cubeUV_m4 - cubeUV_m1 ) / ( cubeUV_r1 - cubeUV_r4 ) + cubeUV_m1;
		} else if ( roughness >= cubeUV_r5 ) {
			mip = ( cubeUV_r4 - roughness ) * ( cubeUV_m5 - cubeUV_m4 ) / ( cubeUV_r4 - cubeUV_r5 ) + cubeUV_m4;
		} else if ( roughness >= cubeUV_r6 ) {
			mip = ( cubeUV_r5 - roughness ) * ( cubeUV_m6 - cubeUV_m5 ) / ( cubeUV_r5 - cubeUV_r6 ) + cubeUV_m5;
		} else {
			mip = - 2.0 * log2( 1.16 * roughness );		}
		return mip;
	}
	vec4 textureCubeUV( sampler2D envMap, vec3 sampleDir, float roughness ) {
		float mip = clamp( roughnessToMip( roughness ), cubeUV_m0, CUBEUV_MAX_MIP );
		float mipF = fract( mip );
		float mipInt = floor( mip );
		vec3 color0 = bilinearCubeUV( envMap, sampleDir, mipInt );
		if ( mipF == 0.0 ) {
			return vec4( color0, 1.0 );
		} else {
			vec3 color1 = bilinearCubeUV( envMap, sampleDir, mipInt + 1.0 );
			return vec4( mix( color0, color1, mipF ), 1.0 );
		}
	}
#endif`,Yp=`vec3 transformedNormal = objectNormal;
#ifdef USE_TANGENT
	vec3 transformedTangent = objectTangent;
#endif
#ifdef USE_BATCHING
	mat3 bm = mat3( batchingMatrix );
	transformedNormal /= vec3( dot( bm[ 0 ], bm[ 0 ] ), dot( bm[ 1 ], bm[ 1 ] ), dot( bm[ 2 ], bm[ 2 ] ) );
	transformedNormal = bm * transformedNormal;
	#ifdef USE_TANGENT
		transformedTangent = bm * transformedTangent;
	#endif
#endif
#ifdef USE_INSTANCING
	mat3 im = mat3( instanceMatrix );
	transformedNormal /= vec3( dot( im[ 0 ], im[ 0 ] ), dot( im[ 1 ], im[ 1 ] ), dot( im[ 2 ], im[ 2 ] ) );
	transformedNormal = im * transformedNormal;
	#ifdef USE_TANGENT
		transformedTangent = im * transformedTangent;
	#endif
#endif
transformedNormal = normalMatrix * transformedNormal;
#ifdef FLIP_SIDED
	transformedNormal = - transformedNormal;
#endif
#ifdef USE_TANGENT
	transformedTangent = ( modelViewMatrix * vec4( transformedTangent, 0.0 ) ).xyz;
#endif`,Zp=`#ifdef USE_DISPLACEMENTMAP
	uniform sampler2D displacementMap;
	uniform float displacementScale;
	uniform float displacementBias;
#endif`,$p=`#ifdef USE_DISPLACEMENTMAP
	transformed += normalize( objectNormal ) * ( texture2D( displacementMap, vDisplacementMapUv ).x * displacementScale + displacementBias );
#endif`,Jp=`#ifdef USE_EMISSIVEMAP
	vec4 emissiveColor = texture2D( emissiveMap, vEmissiveMapUv );
	#ifdef DECODE_VIDEO_TEXTURE_EMISSIVE
		emissiveColor = sRGBTransferEOTF( emissiveColor );
	#endif
	totalEmissiveRadiance *= emissiveColor.rgb;
#endif`,Kp=`#ifdef USE_EMISSIVEMAP
	uniform sampler2D emissiveMap;
#endif`,jp="gl_FragColor = linearToOutputTexel( gl_FragColor );",Qp=`vec4 LinearTransferOETF( in vec4 value ) {
	return value;
}
vec4 sRGBTransferEOTF( in vec4 value ) {
	return vec4( mix( pow( value.rgb * 0.9478672986 + vec3( 0.0521327014 ), vec3( 2.4 ) ), value.rgb * 0.0773993808, vec3( lessThanEqual( value.rgb, vec3( 0.04045 ) ) ) ), value.a );
}
vec4 sRGBTransferOETF( in vec4 value ) {
	return vec4( mix( pow( value.rgb, vec3( 0.41666 ) ) * 1.055 - vec3( 0.055 ), value.rgb * 12.92, vec3( lessThanEqual( value.rgb, vec3( 0.0031308 ) ) ) ), value.a );
}`,t0=`#ifdef USE_ENVMAP
	#ifdef ENV_WORLDPOS
		vec3 cameraToFrag;
		if ( isOrthographic ) {
			cameraToFrag = normalize( vec3( - viewMatrix[ 0 ][ 2 ], - viewMatrix[ 1 ][ 2 ], - viewMatrix[ 2 ][ 2 ] ) );
		} else {
			cameraToFrag = normalize( vWorldPosition - cameraPosition );
		}
		vec3 worldNormal = transformNormalByInverseViewMatrix( normal, viewMatrix );
		#ifdef ENVMAP_MODE_REFLECTION
			vec3 reflectVec = reflect( cameraToFrag, worldNormal );
		#else
			vec3 reflectVec = refract( cameraToFrag, worldNormal, refractionRatio );
		#endif
	#else
		vec3 reflectVec = vReflect;
	#endif
	#ifdef ENVMAP_TYPE_CUBE
		vec4 envColor = textureCube( envMap, envMapRotation * reflectVec );
		#ifdef ENVMAP_BLENDING_MULTIPLY
			outgoingLight = mix( outgoingLight, outgoingLight * envColor.xyz, specularStrength * reflectivity );
		#elif defined( ENVMAP_BLENDING_MIX )
			outgoingLight = mix( outgoingLight, envColor.xyz, specularStrength * reflectivity );
		#elif defined( ENVMAP_BLENDING_ADD )
			outgoingLight += envColor.xyz * specularStrength * reflectivity;
		#endif
	#endif
#endif`,e0=`#ifdef USE_ENVMAP
	uniform float envMapIntensity;
	uniform mat3 envMapRotation;
	#ifdef ENVMAP_TYPE_CUBE
		uniform samplerCube envMap;
	#else
		uniform sampler2D envMap;
	#endif
#endif`,i0=`#ifdef USE_ENVMAP
	uniform float reflectivity;
	#if defined( USE_BUMPMAP ) || defined( USE_NORMALMAP ) || defined( PHONG ) || defined( LAMBERT )
		#define ENV_WORLDPOS
	#endif
	#ifdef ENV_WORLDPOS
		varying vec3 vWorldPosition;
		uniform float refractionRatio;
	#else
		varying vec3 vReflect;
	#endif
#endif`,n0=`#ifdef USE_ENVMAP
	#if defined( USE_BUMPMAP ) || defined( USE_NORMALMAP ) || defined( PHONG ) || defined( LAMBERT )
		#define ENV_WORLDPOS
	#endif
	#ifdef ENV_WORLDPOS
		
		varying vec3 vWorldPosition;
	#else
		varying vec3 vReflect;
		uniform float refractionRatio;
	#endif
#endif`,s0=`#ifdef USE_ENVMAP
	#ifdef ENV_WORLDPOS
		vWorldPosition = worldPosition.xyz;
	#else
		vec3 cameraToVertex;
		if ( isOrthographic ) {
			cameraToVertex = normalize( vec3( - viewMatrix[ 0 ][ 2 ], - viewMatrix[ 1 ][ 2 ], - viewMatrix[ 2 ][ 2 ] ) );
		} else {
			cameraToVertex = normalize( worldPosition.xyz - cameraPosition );
		}
		vec3 worldNormal = transformNormalByInverseViewMatrix( transformedNormal, viewMatrix );
		#ifdef ENVMAP_MODE_REFLECTION
			vReflect = reflect( cameraToVertex, worldNormal );
		#else
			vReflect = refract( cameraToVertex, worldNormal, refractionRatio );
		#endif
	#endif
#endif`,r0=`#ifdef USE_FOG
	vFogDepth = - mvPosition.z;
#endif`,a0=`#ifdef USE_FOG
	varying float vFogDepth;
#endif`,o0=`#ifdef USE_FOG
	#ifdef FOG_EXP2
		float fogFactor = 1.0 - exp( - fogDensity * fogDensity * vFogDepth * vFogDepth );
	#else
		float fogFactor = smoothstep( fogNear, fogFar, vFogDepth );
	#endif
	gl_FragColor.rgb = mix( gl_FragColor.rgb, fogColor, fogFactor );
#endif`,l0=`#ifdef USE_FOG
	uniform vec3 fogColor;
	varying float vFogDepth;
	#ifdef FOG_EXP2
		uniform float fogDensity;
	#else
		uniform float fogNear;
		uniform float fogFar;
	#endif
#endif`,h0=`#ifdef USE_GRADIENTMAP
	uniform sampler2D gradientMap;
#endif
vec3 getGradientIrradiance( vec3 normal, vec3 lightDirection ) {
	float dotNL = dot( normal, lightDirection );
	vec2 coord = vec2( dotNL * 0.5 + 0.5, 0.0 );
	#ifdef USE_GRADIENTMAP
		return vec3( texture2D( gradientMap, coord ).r );
	#else
		vec2 fw = fwidth( coord ) * 0.5;
		return mix( vec3( 0.7 ), vec3( 1.0 ), smoothstep( 0.7 - fw.x, 0.7 + fw.x, coord.x ) );
	#endif
}`,c0=`#ifdef USE_LIGHTMAP
	uniform sampler2D lightMap;
	uniform float lightMapIntensity;
#endif`,u0=`LambertMaterial material;
material.diffuseColor = diffuseColor.rgb;
material.specularStrength = specularStrength;`,d0=`varying vec3 vViewPosition;
struct LambertMaterial {
	vec3 diffuseColor;
	float specularStrength;
};
void RE_Direct_Lambert( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in LambertMaterial material, inout ReflectedLight reflectedLight ) {
	float dotNL = saturate( dot( geometryNormal, directLight.direction ) );
	vec3 irradiance = dotNL * directLight.color;
	reflectedLight.directDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
void RE_IndirectDiffuse_Lambert( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in LambertMaterial material, inout ReflectedLight reflectedLight ) {
	reflectedLight.indirectDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
#define RE_Direct				RE_Direct_Lambert
#define RE_IndirectDiffuse		RE_IndirectDiffuse_Lambert`,f0=`uniform bool receiveShadow;
uniform vec3 ambientLightColor;
#if defined( USE_LIGHT_PROBES )
	uniform vec3 lightProbe[ 9 ];
#endif
vec3 shGetIrradianceAt( in vec3 normal, in vec3 shCoefficients[ 9 ] ) {
	float x = normal.x, y = normal.y, z = normal.z;
	vec3 result = shCoefficients[ 0 ] * 0.886227;
	result += shCoefficients[ 1 ] * 2.0 * 0.511664 * y;
	result += shCoefficients[ 2 ] * 2.0 * 0.511664 * z;
	result += shCoefficients[ 3 ] * 2.0 * 0.511664 * x;
	result += shCoefficients[ 4 ] * 2.0 * 0.429043 * x * y;
	result += shCoefficients[ 5 ] * 2.0 * 0.429043 * y * z;
	result += shCoefficients[ 6 ] * ( 0.743125 * z * z - 0.247708 );
	result += shCoefficients[ 7 ] * 2.0 * 0.429043 * x * z;
	result += shCoefficients[ 8 ] * 0.429043 * ( x * x - y * y );
	return result;
}
vec3 getLightProbeIrradiance( const in vec3 lightProbe[ 9 ], const in vec3 normal ) {
	vec3 worldNormal = transformNormalByInverseViewMatrix( normal, viewMatrix );
	vec3 irradiance = shGetIrradianceAt( worldNormal, lightProbe );
	return irradiance;
}
vec3 getAmbientLightIrradiance( const in vec3 ambientLightColor ) {
	vec3 irradiance = ambientLightColor;
	return irradiance;
}
float getDistanceAttenuation( const in float lightDistance, const in float cutoffDistance, const in float decayExponent ) {
	float distanceFalloff = 1.0 / max( pow( lightDistance, decayExponent ), 0.01 );
	if ( cutoffDistance > 0.0 ) {
		distanceFalloff *= pow2( saturate( 1.0 - pow4( lightDistance / cutoffDistance ) ) );
	}
	return distanceFalloff;
}
float getSpotAttenuation( const in float coneCosine, const in float penumbraCosine, const in float angleCosine ) {
	return smoothstep( coneCosine, penumbraCosine, angleCosine );
}
#if NUM_DIR_LIGHTS > 0
	struct DirectionalLight {
		vec3 direction;
		vec3 color;
	};
	uniform DirectionalLight directionalLights[ NUM_DIR_LIGHTS ];
	void getDirectionalLightInfo( const in DirectionalLight directionalLight, out IncidentLight light ) {
		light.color = directionalLight.color;
		light.direction = directionalLight.direction;
		light.visible = true;
	}
#endif
#if NUM_POINT_LIGHTS > 0
	struct PointLight {
		vec3 position;
		vec3 color;
		float distance;
		float decay;
	};
	uniform PointLight pointLights[ NUM_POINT_LIGHTS ];
	void getPointLightInfo( const in PointLight pointLight, const in vec3 geometryPosition, out IncidentLight light ) {
		vec3 lVector = pointLight.position - geometryPosition;
		light.direction = normalize( lVector );
		float lightDistance = length( lVector );
		light.color = pointLight.color;
		light.color *= getDistanceAttenuation( lightDistance, pointLight.distance, pointLight.decay );
		light.visible = ( light.color != vec3( 0.0 ) );
	}
#endif
#if NUM_SPOT_LIGHTS > 0
	struct SpotLight {
		vec3 position;
		vec3 direction;
		vec3 color;
		float distance;
		float decay;
		float coneCos;
		float penumbraCos;
	};
	uniform SpotLight spotLights[ NUM_SPOT_LIGHTS ];
	void getSpotLightInfo( const in SpotLight spotLight, const in vec3 geometryPosition, out IncidentLight light ) {
		vec3 lVector = spotLight.position - geometryPosition;
		light.direction = normalize( lVector );
		float angleCos = dot( light.direction, spotLight.direction );
		float spotAttenuation = getSpotAttenuation( spotLight.coneCos, spotLight.penumbraCos, angleCos );
		if ( spotAttenuation > 0.0 ) {
			float lightDistance = length( lVector );
			light.color = spotLight.color * spotAttenuation;
			light.color *= getDistanceAttenuation( lightDistance, spotLight.distance, spotLight.decay );
			light.visible = ( light.color != vec3( 0.0 ) );
		} else {
			light.color = vec3( 0.0 );
			light.visible = false;
		}
	}
#endif
#if NUM_RECT_AREA_LIGHTS > 0
	struct RectAreaLight {
		vec3 color;
		vec3 position;
		vec3 halfWidth;
		vec3 halfHeight;
	};
	uniform sampler2D ltc_1;	uniform sampler2D ltc_2;
	uniform RectAreaLight rectAreaLights[ NUM_RECT_AREA_LIGHTS ];
#endif
#if NUM_HEMI_LIGHTS > 0
	struct HemisphereLight {
		vec3 direction;
		vec3 skyColor;
		vec3 groundColor;
	};
	uniform HemisphereLight hemisphereLights[ NUM_HEMI_LIGHTS ];
	vec3 getHemisphereLightIrradiance( const in HemisphereLight hemiLight, const in vec3 normal ) {
		float dotNL = dot( normal, hemiLight.direction );
		float hemiDiffuseWeight = 0.5 * dotNL + 0.5;
		vec3 irradiance = mix( hemiLight.groundColor, hemiLight.skyColor, hemiDiffuseWeight );
		return irradiance;
	}
#endif
#include <lightprobes_pars_fragment>`,p0=`#ifdef USE_ENVMAP
	vec3 getIBLIrradiance( const in vec3 normal ) {
		#ifdef ENVMAP_TYPE_CUBE_UV
			vec3 worldNormal = transformNormalByInverseViewMatrix( normal, viewMatrix );
			vec4 envMapColor = textureCubeUV( envMap, envMapRotation * worldNormal, 1.0 );
			return PI * envMapColor.rgb * envMapIntensity;
		#else
			return vec3( 0.0 );
		#endif
	}
	vec3 getIBLRadiance( const in vec3 viewDir, const in vec3 normal, const in float roughness ) {
		#ifdef ENVMAP_TYPE_CUBE_UV
			vec3 reflectVec = reflect( - viewDir, normal );
			reflectVec = normalize( mix( reflectVec, normal, pow4( roughness ) ) );
			reflectVec = transformDirectionByInverseViewMatrix( reflectVec, viewMatrix );
			vec4 envMapColor = textureCubeUV( envMap, envMapRotation * reflectVec, roughness );
			return envMapColor.rgb * envMapIntensity;
		#else
			return vec3( 0.0 );
		#endif
	}
	#ifdef USE_ANISOTROPY
		vec3 getIBLAnisotropyRadiance( const in vec3 viewDir, const in vec3 normal, const in float roughness, const in vec3 bitangent, const in float anisotropy ) {
			#ifdef ENVMAP_TYPE_CUBE_UV
				vec3 bentNormal = cross( bitangent, viewDir );
				bentNormal = normalize( cross( bentNormal, bitangent ) );
				bentNormal = normalize( mix( bentNormal, normal, pow2( pow2( 1.0 - anisotropy * ( 1.0 - roughness ) ) ) ) );
				return getIBLRadiance( viewDir, bentNormal, roughness );
			#else
				return vec3( 0.0 );
			#endif
		}
	#endif
#endif`,m0=`ToonMaterial material;
material.diffuseColor = diffuseColor.rgb;`,g0=`varying vec3 vViewPosition;
struct ToonMaterial {
	vec3 diffuseColor;
};
void RE_Direct_Toon( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in ToonMaterial material, inout ReflectedLight reflectedLight ) {
	vec3 irradiance = getGradientIrradiance( geometryNormal, directLight.direction ) * directLight.color;
	reflectedLight.directDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
void RE_IndirectDiffuse_Toon( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in ToonMaterial material, inout ReflectedLight reflectedLight ) {
	reflectedLight.indirectDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
#define RE_Direct				RE_Direct_Toon
#define RE_IndirectDiffuse		RE_IndirectDiffuse_Toon`,x0=`BlinnPhongMaterial material;
material.diffuseColor = diffuseColor.rgb;
material.specularColor = specular;
material.specularShininess = shininess;
material.specularStrength = specularStrength;`,_0=`varying vec3 vViewPosition;
struct BlinnPhongMaterial {
	vec3 diffuseColor;
	vec3 specularColor;
	float specularShininess;
	float specularStrength;
};
void RE_Direct_BlinnPhong( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in BlinnPhongMaterial material, inout ReflectedLight reflectedLight ) {
	float dotNL = saturate( dot( geometryNormal, directLight.direction ) );
	vec3 irradiance = dotNL * directLight.color;
	reflectedLight.directDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
	reflectedLight.directSpecular += irradiance * BRDF_BlinnPhong( directLight.direction, geometryViewDir, geometryNormal, material.specularColor, material.specularShininess ) * material.specularStrength;
}
void RE_IndirectDiffuse_BlinnPhong( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in BlinnPhongMaterial material, inout ReflectedLight reflectedLight ) {
	reflectedLight.indirectDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
#define RE_Direct				RE_Direct_BlinnPhong
#define RE_IndirectDiffuse		RE_IndirectDiffuse_BlinnPhong`,y0=`PhysicalMaterial material;
material.diffuseColor = diffuseColor.rgb;
material.diffuseContribution = diffuseColor.rgb * ( 1.0 - metalnessFactor );
material.metalness = metalnessFactor;
vec3 dxy = max( abs( dFdx( nonPerturbedNormal ) ), abs( dFdy( nonPerturbedNormal ) ) );
float geometryRoughness = max( max( dxy.x, dxy.y ), dxy.z );
material.roughness = max( roughnessFactor, 0.0525 );material.roughness += geometryRoughness;
material.roughness = min( material.roughness, 1.0 );
#ifdef IOR
	material.ior = ior;
	#ifdef USE_SPECULAR
		float specularIntensityFactor = specularIntensity;
		vec3 specularColorFactor = specularColor;
		#ifdef USE_SPECULAR_COLORMAP
			specularColorFactor *= texture2D( specularColorMap, vSpecularColorMapUv ).rgb;
		#endif
		#ifdef USE_SPECULAR_INTENSITYMAP
			specularIntensityFactor *= texture2D( specularIntensityMap, vSpecularIntensityMapUv ).a;
		#endif
		material.specularF90 = mix( specularIntensityFactor, 1.0, metalnessFactor );
	#else
		float specularIntensityFactor = 1.0;
		vec3 specularColorFactor = vec3( 1.0 );
		material.specularF90 = 1.0;
	#endif
	material.specularColor = min( pow2( ( material.ior - 1.0 ) / ( material.ior + 1.0 ) ) * specularColorFactor, vec3( 1.0 ) ) * specularIntensityFactor;
	material.specularColorBlended = mix( material.specularColor, diffuseColor.rgb, metalnessFactor );
#else
	material.specularColor = vec3( 0.04 );
	material.specularColorBlended = mix( material.specularColor, diffuseColor.rgb, metalnessFactor );
	material.specularF90 = 1.0;
#endif
#ifdef USE_CLEARCOAT
	material.clearcoat = clearcoat;
	material.clearcoatRoughness = clearcoatRoughness;
	material.clearcoatF0 = vec3( 0.04 );
	material.clearcoatF90 = 1.0;
	#ifdef USE_CLEARCOATMAP
		material.clearcoat *= texture2D( clearcoatMap, vClearcoatMapUv ).x;
	#endif
	#ifdef USE_CLEARCOAT_ROUGHNESSMAP
		material.clearcoatRoughness *= texture2D( clearcoatRoughnessMap, vClearcoatRoughnessMapUv ).y;
	#endif
	material.clearcoat = saturate( material.clearcoat );	material.clearcoatRoughness = max( material.clearcoatRoughness, 0.0525 );
	material.clearcoatRoughness += geometryRoughness;
	material.clearcoatRoughness = min( material.clearcoatRoughness, 1.0 );
#endif
#ifdef USE_DISPERSION
	material.dispersion = dispersion;
#endif
#ifdef USE_IRIDESCENCE
	material.iridescence = iridescence;
	material.iridescenceIOR = iridescenceIOR;
	#ifdef USE_IRIDESCENCEMAP
		material.iridescence *= texture2D( iridescenceMap, vIridescenceMapUv ).r;
	#endif
	#ifdef USE_IRIDESCENCE_THICKNESSMAP
		material.iridescenceThickness = (iridescenceThicknessMaximum - iridescenceThicknessMinimum) * texture2D( iridescenceThicknessMap, vIridescenceThicknessMapUv ).g + iridescenceThicknessMinimum;
	#else
		material.iridescenceThickness = iridescenceThicknessMaximum;
	#endif
#endif
#ifdef USE_SHEEN
	material.sheenColor = sheenColor;
	#ifdef USE_SHEEN_COLORMAP
		material.sheenColor *= texture2D( sheenColorMap, vSheenColorMapUv ).rgb;
	#endif
	material.sheenRoughness = clamp( sheenRoughness, 0.0001, 1.0 );
	#ifdef USE_SHEEN_ROUGHNESSMAP
		material.sheenRoughness *= texture2D( sheenRoughnessMap, vSheenRoughnessMapUv ).a;
	#endif
#endif
#ifdef USE_ANISOTROPY
	#ifdef USE_ANISOTROPYMAP
		mat2 anisotropyMat = mat2( anisotropyVector.x, anisotropyVector.y, - anisotropyVector.y, anisotropyVector.x );
		vec3 anisotropyPolar = texture2D( anisotropyMap, vAnisotropyMapUv ).rgb;
		vec2 anisotropyV = anisotropyMat * normalize( 2.0 * anisotropyPolar.rg - vec2( 1.0 ) ) * anisotropyPolar.b;
	#else
		vec2 anisotropyV = anisotropyVector;
	#endif
	material.anisotropy = length( anisotropyV );
	if( material.anisotropy == 0.0 ) {
		anisotropyV = vec2( 1.0, 0.0 );
	} else {
		anisotropyV /= material.anisotropy;
		material.anisotropy = saturate( material.anisotropy );
	}
	material.alphaT = mix( pow2( material.roughness ), 1.0, pow2( material.anisotropy ) );
	material.anisotropyT = tbn[ 0 ] * anisotropyV.x + tbn[ 1 ] * anisotropyV.y;
	material.anisotropyB = tbn[ 1 ] * anisotropyV.x - tbn[ 0 ] * anisotropyV.y;
#endif`,v0=`uniform sampler2D dfgLUT;
struct PhysicalMaterial {
	vec3 diffuseColor;
	vec3 diffuseContribution;
	vec3 specularColor;
	vec3 specularColorBlended;
	float roughness;
	float metalness;
	float specularF90;
	float dispersion;
	#ifdef USE_CLEARCOAT
		float clearcoat;
		float clearcoatRoughness;
		vec3 clearcoatF0;
		float clearcoatF90;
	#endif
	#ifdef USE_IRIDESCENCE
		float iridescence;
		float iridescenceIOR;
		float iridescenceThickness;
		vec3 iridescenceFresnel;
		vec3 iridescenceF0;
		vec3 iridescenceFresnelDielectric;
		vec3 iridescenceFresnelMetallic;
	#endif
	#ifdef USE_SHEEN
		vec3 sheenColor;
		float sheenRoughness;
	#endif
	#ifdef IOR
		float ior;
	#endif
	#ifdef USE_TRANSMISSION
		float transmission;
		float transmissionAlpha;
		float thickness;
		float attenuationDistance;
		vec3 attenuationColor;
	#endif
	#ifdef USE_ANISOTROPY
		float anisotropy;
		float alphaT;
		vec3 anisotropyT;
		vec3 anisotropyB;
	#endif
};
vec3 clearcoatSpecularDirect = vec3( 0.0 );
vec3 clearcoatSpecularIndirect = vec3( 0.0 );
vec3 sheenSpecularDirect = vec3( 0.0 );
vec3 sheenSpecularIndirect = vec3(0.0 );
vec3 Schlick_to_F0( const in vec3 f, const in float f90, const in float dotVH ) {
    float x = clamp( 1.0 - dotVH, 0.0, 1.0 );
    float x2 = x * x;
    float x5 = clamp( x * x2 * x2, 0.0, 0.9999 );
    return ( f - vec3( f90 ) * x5 ) / ( 1.0 - x5 );
}
float V_GGX_SmithCorrelated( const in float alpha, const in float dotNL, const in float dotNV ) {
	float a2 = pow2( alpha );
	float gv = dotNL * sqrt( a2 + ( 1.0 - a2 ) * pow2( dotNV ) );
	float gl = dotNV * sqrt( a2 + ( 1.0 - a2 ) * pow2( dotNL ) );
	return 0.5 / max( gv + gl, EPSILON );
}
float D_GGX( const in float alpha, const in float dotNH ) {
	float a2 = pow2( alpha );
	float denom = pow2( dotNH ) * ( a2 - 1.0 ) + 1.0;
	return RECIPROCAL_PI * a2 / pow2( denom );
}
#ifdef USE_ANISOTROPY
	float V_GGX_SmithCorrelated_Anisotropic( const in float alphaT, const in float alphaB, const in float dotTV, const in float dotBV, const in float dotTL, const in float dotBL, const in float dotNV, const in float dotNL ) {
		float gv = dotNL * length( vec3( alphaT * dotTV, alphaB * dotBV, dotNV ) );
		float gl = dotNV * length( vec3( alphaT * dotTL, alphaB * dotBL, dotNL ) );
		return 0.5 / max( gv + gl, EPSILON );
	}
	float D_GGX_Anisotropic( const in float alphaT, const in float alphaB, const in float dotNH, const in float dotTH, const in float dotBH ) {
		float a2 = alphaT * alphaB;
		highp vec3 v = vec3( alphaB * dotTH, alphaT * dotBH, a2 * dotNH );
		highp float v2 = dot( v, v );
		float w2 = a2 / v2;
		return RECIPROCAL_PI * a2 * pow2 ( w2 );
	}
#endif
#ifdef USE_CLEARCOAT
	vec3 BRDF_GGX_Clearcoat( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in PhysicalMaterial material) {
		vec3 f0 = material.clearcoatF0;
		float f90 = material.clearcoatF90;
		float roughness = material.clearcoatRoughness;
		float alpha = pow2( roughness );
		vec3 halfDir = normalize( lightDir + viewDir );
		float dotNL = saturate( dot( normal, lightDir ) );
		float dotNV = saturate( dot( normal, viewDir ) );
		float dotNH = saturate( dot( normal, halfDir ) );
		float dotVH = saturate( dot( viewDir, halfDir ) );
		vec3 F = F_Schlick( f0, f90, dotVH );
		float V = V_GGX_SmithCorrelated( alpha, dotNL, dotNV );
		float D = D_GGX( alpha, dotNH );
		return F * ( V * D );
	}
#endif
vec3 BRDF_GGX( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in PhysicalMaterial material ) {
	vec3 f0 = material.specularColorBlended;
	float f90 = material.specularF90;
	float roughness = material.roughness;
	float alpha = pow2( roughness );
	vec3 halfDir = normalize( lightDir + viewDir );
	float dotNL = saturate( dot( normal, lightDir ) );
	float dotNV = saturate( dot( normal, viewDir ) );
	float dotNH = saturate( dot( normal, halfDir ) );
	float dotVH = saturate( dot( viewDir, halfDir ) );
	vec3 F = F_Schlick( f0, f90, dotVH );
	#ifdef USE_IRIDESCENCE
		F = mix( F, material.iridescenceFresnel, material.iridescence );
	#endif
	#ifdef USE_ANISOTROPY
		float dotTL = dot( material.anisotropyT, lightDir );
		float dotTV = dot( material.anisotropyT, viewDir );
		float dotTH = dot( material.anisotropyT, halfDir );
		float dotBL = dot( material.anisotropyB, lightDir );
		float dotBV = dot( material.anisotropyB, viewDir );
		float dotBH = dot( material.anisotropyB, halfDir );
		float V = V_GGX_SmithCorrelated_Anisotropic( material.alphaT, alpha, dotTV, dotBV, dotTL, dotBL, dotNV, dotNL );
		float D = D_GGX_Anisotropic( material.alphaT, alpha, dotNH, dotTH, dotBH );
	#else
		float V = V_GGX_SmithCorrelated( alpha, dotNL, dotNV );
		float D = D_GGX( alpha, dotNH );
	#endif
	return F * ( V * D );
}
vec2 LTC_Uv( const in vec3 N, const in vec3 V, const in float roughness ) {
	const float LUT_SIZE = 64.0;
	const float LUT_SCALE = ( LUT_SIZE - 1.0 ) / LUT_SIZE;
	const float LUT_BIAS = 0.5 / LUT_SIZE;
	float dotNV = saturate( dot( N, V ) );
	vec2 uv = vec2( roughness, sqrt( 1.0 - dotNV ) );
	uv = uv * LUT_SCALE + LUT_BIAS;
	return uv;
}
float LTC_ClippedSphereFormFactor( const in vec3 f ) {
	float l = length( f );
	return max( ( l * l + f.z ) / ( l + 1.0 ), 0.0 );
}
vec3 LTC_EdgeVectorFormFactor( const in vec3 v1, const in vec3 v2 ) {
	float x = dot( v1, v2 );
	float y = abs( x );
	float a = 0.8543985 + ( 0.4965155 + 0.0145206 * y ) * y;
	float b = 3.4175940 + ( 4.1616724 + y ) * y;
	float v = a / b;
	float theta_sintheta = ( x > 0.0 ) ? v : 0.5 * inversesqrt( max( 1.0 - x * x, 1e-7 ) ) - v;
	return cross( v1, v2 ) * theta_sintheta;
}
vec3 LTC_Evaluate( const in vec3 N, const in vec3 V, const in vec3 P, const in mat3 mInv, const in vec3 rectCoords[ 4 ] ) {
	vec3 v1 = rectCoords[ 1 ] - rectCoords[ 0 ];
	vec3 v2 = rectCoords[ 3 ] - rectCoords[ 0 ];
	vec3 lightNormal = cross( v1, v2 );
	if( dot( lightNormal, P - rectCoords[ 0 ] ) < 0.0 ) return vec3( 0.0 );
	vec3 T1, T2;
	T1 = normalize( V - N * dot( V, N ) );
	T2 = - cross( N, T1 );
	mat3 mat = mInv * transpose( mat3( T1, T2, N ) );
	vec3 coords[ 4 ];
	coords[ 0 ] = mat * ( rectCoords[ 0 ] - P );
	coords[ 1 ] = mat * ( rectCoords[ 1 ] - P );
	coords[ 2 ] = mat * ( rectCoords[ 2 ] - P );
	coords[ 3 ] = mat * ( rectCoords[ 3 ] - P );
	coords[ 0 ] = normalize( coords[ 0 ] );
	coords[ 1 ] = normalize( coords[ 1 ] );
	coords[ 2 ] = normalize( coords[ 2 ] );
	coords[ 3 ] = normalize( coords[ 3 ] );
	vec3 vectorFormFactor = vec3( 0.0 );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 0 ], coords[ 1 ] );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 1 ], coords[ 2 ] );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 2 ], coords[ 3 ] );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 3 ], coords[ 0 ] );
	float result = LTC_ClippedSphereFormFactor( vectorFormFactor );
	return vec3( result );
}
#if defined( USE_SHEEN )
float D_Charlie( float roughness, float dotNH ) {
	float alpha = pow2( roughness );
	float invAlpha = 1.0 / alpha;
	float cos2h = dotNH * dotNH;
	float sin2h = max( 1.0 - cos2h, 0.0078125 );
	return ( 2.0 + invAlpha ) * pow( sin2h, invAlpha * 0.5 ) / ( 2.0 * PI );
}
float V_Neubelt( float dotNV, float dotNL ) {
	return saturate( 1.0 / ( 4.0 * ( dotNL + dotNV - dotNL * dotNV ) ) );
}
vec3 BRDF_Sheen( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, vec3 sheenColor, const in float sheenRoughness ) {
	vec3 halfDir = normalize( lightDir + viewDir );
	float dotNL = saturate( dot( normal, lightDir ) );
	float dotNV = saturate( dot( normal, viewDir ) );
	float dotNH = saturate( dot( normal, halfDir ) );
	float D = D_Charlie( sheenRoughness, dotNH );
	float V = V_Neubelt( dotNV, dotNL );
	return sheenColor * ( D * V );
}
#endif
float IBLSheenBRDF( const in vec3 normal, const in vec3 viewDir, const in float roughness ) {
	float dotNV = saturate( dot( normal, viewDir ) );
	float r2 = roughness * roughness;
	float rInv = 1.0 / ( roughness + 0.1 );
	float a = -1.9362 + 1.0678 * roughness + 0.4573 * r2 - 0.8469 * rInv;
	float b = -0.6014 + 0.5538 * roughness - 0.4670 * r2 - 0.1255 * rInv;
	float DG = exp( a * dotNV + b );
	return saturate( DG );
}
vec3 EnvironmentBRDF( const in vec3 normal, const in vec3 viewDir, const in vec3 specularColor, const in float specularF90, const in float roughness ) {
	float dotNV = saturate( dot( normal, viewDir ) );
	vec2 fab = texture2D( dfgLUT, vec2( roughness, dotNV ) ).rg;
	return specularColor * fab.x + specularF90 * fab.y;
}
#ifdef USE_IRIDESCENCE
void computeMultiscatteringIridescence( const in vec3 normal, const in vec3 viewDir, const in vec3 specularColor, const in float specularF90, const in float iridescence, const in vec3 iridescenceF0, const in float roughness, inout vec3 singleScatter, inout vec3 multiScatter ) {
#else
void computeMultiscattering( const in vec3 normal, const in vec3 viewDir, const in vec3 specularColor, const in float specularF90, const in float roughness, inout vec3 singleScatter, inout vec3 multiScatter ) {
#endif
	float dotNV = saturate( dot( normal, viewDir ) );
	vec2 fab = texture2D( dfgLUT, vec2( roughness, dotNV ) ).rg;
	#ifdef USE_IRIDESCENCE
		vec3 Fr = mix( specularColor, iridescenceF0, iridescence );
	#else
		vec3 Fr = specularColor;
	#endif
	vec3 FssEss = Fr * fab.x + specularF90 * fab.y;
	float Ess = fab.x + fab.y;
	float Ems = 1.0 - Ess;
	vec3 Favg = Fr + ( 1.0 - Fr ) * 0.047619;	vec3 Fms = FssEss * Favg / ( 1.0 - Ems * Favg );
	singleScatter += FssEss;
	multiScatter += Fms * Ems;
}
vec3 BRDF_GGX_Multiscatter( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in PhysicalMaterial material ) {
	vec3 singleScatter = BRDF_GGX( lightDir, viewDir, normal, material );
	float dotNL = saturate( dot( normal, lightDir ) );
	float dotNV = saturate( dot( normal, viewDir ) );
	vec2 dfgV = texture2D( dfgLUT, vec2( material.roughness, dotNV ) ).rg;
	vec2 dfgL = texture2D( dfgLUT, vec2( material.roughness, dotNL ) ).rg;
	vec3 FssEss_V = material.specularColorBlended * dfgV.x + material.specularF90 * dfgV.y;
	vec3 FssEss_L = material.specularColorBlended * dfgL.x + material.specularF90 * dfgL.y;
	float Ess_V = dfgV.x + dfgV.y;
	float Ess_L = dfgL.x + dfgL.y;
	float Ems_V = 1.0 - Ess_V;
	float Ems_L = 1.0 - Ess_L;
	vec3 Favg = material.specularColorBlended + ( 1.0 - material.specularColorBlended ) * 0.047619;
	vec3 Fms = FssEss_V * FssEss_L * Favg / ( 1.0 - Ems_V * Ems_L * Favg + EPSILON );
	float compensationFactor = Ems_V * Ems_L;
	vec3 multiScatter = Fms * compensationFactor;
	return singleScatter + multiScatter;
}
#if NUM_RECT_AREA_LIGHTS > 0
	void RE_Direct_RectArea_Physical( const in RectAreaLight rectAreaLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight ) {
		vec3 normal = geometryNormal;
		vec3 viewDir = geometryViewDir;
		vec3 position = geometryPosition;
		vec3 lightPos = rectAreaLight.position;
		vec3 halfWidth = rectAreaLight.halfWidth;
		vec3 halfHeight = rectAreaLight.halfHeight;
		vec3 lightColor = rectAreaLight.color;
		float roughness = material.roughness;
		vec3 rectCoords[ 4 ];
		rectCoords[ 0 ] = lightPos + halfWidth - halfHeight;		rectCoords[ 1 ] = lightPos - halfWidth - halfHeight;
		rectCoords[ 2 ] = lightPos - halfWidth + halfHeight;
		rectCoords[ 3 ] = lightPos + halfWidth + halfHeight;
		vec2 uv = LTC_Uv( normal, viewDir, roughness );
		vec4 t1 = texture2D( ltc_1, uv );
		vec4 t2 = texture2D( ltc_2, uv );
		mat3 mInv = mat3(
			vec3( t1.x, 0, t1.y ),
			vec3(    0, 1,    0 ),
			vec3( t1.z, 0, t1.w )
		);
		vec3 fresnel = ( material.specularColorBlended * t2.x + ( material.specularF90 - material.specularColorBlended ) * t2.y );
		reflectedLight.directSpecular += lightColor * fresnel * LTC_Evaluate( normal, viewDir, position, mInv, rectCoords );
		reflectedLight.directDiffuse += lightColor * material.diffuseContribution * LTC_Evaluate( normal, viewDir, position, mat3( 1.0 ), rectCoords );
		#ifdef USE_CLEARCOAT
			vec3 Ncc = geometryClearcoatNormal;
			vec2 uvClearcoat = LTC_Uv( Ncc, viewDir, material.clearcoatRoughness );
			vec4 t1Clearcoat = texture2D( ltc_1, uvClearcoat );
			vec4 t2Clearcoat = texture2D( ltc_2, uvClearcoat );
			mat3 mInvClearcoat = mat3(
				vec3( t1Clearcoat.x, 0, t1Clearcoat.y ),
				vec3(             0, 1,             0 ),
				vec3( t1Clearcoat.z, 0, t1Clearcoat.w )
			);
			vec3 fresnelClearcoat = material.clearcoatF0 * t2Clearcoat.x + ( material.clearcoatF90 - material.clearcoatF0 ) * t2Clearcoat.y;
			clearcoatSpecularDirect += lightColor * fresnelClearcoat * LTC_Evaluate( Ncc, viewDir, position, mInvClearcoat, rectCoords );
		#endif
	}
#endif
void RE_Direct_Physical( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight ) {
	float dotNL = saturate( dot( geometryNormal, directLight.direction ) );
	vec3 irradiance = dotNL * directLight.color;
	#ifdef USE_CLEARCOAT
		float dotNLcc = saturate( dot( geometryClearcoatNormal, directLight.direction ) );
		vec3 ccIrradiance = dotNLcc * directLight.color;
		clearcoatSpecularDirect += ccIrradiance * BRDF_GGX_Clearcoat( directLight.direction, geometryViewDir, geometryClearcoatNormal, material );
	#endif
	#ifdef USE_SHEEN
 
 		sheenSpecularDirect += irradiance * BRDF_Sheen( directLight.direction, geometryViewDir, geometryNormal, material.sheenColor, material.sheenRoughness );
 
 		float sheenAlbedoV = IBLSheenBRDF( geometryNormal, geometryViewDir, material.sheenRoughness );
 		float sheenAlbedoL = IBLSheenBRDF( geometryNormal, directLight.direction, material.sheenRoughness );
 
 		float sheenEnergyComp = 1.0 - max3( material.sheenColor ) * max( sheenAlbedoV, sheenAlbedoL );
 
 		irradiance *= sheenEnergyComp;
 
 	#endif
	reflectedLight.directSpecular += irradiance * BRDF_GGX_Multiscatter( directLight.direction, geometryViewDir, geometryNormal, material );
	reflectedLight.directDiffuse += irradiance * BRDF_Lambert( material.diffuseContribution );
}
void RE_IndirectDiffuse_Physical( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight ) {
	vec3 diffuse = irradiance * BRDF_Lambert( material.diffuseContribution );
	#ifdef USE_SHEEN
		float sheenAlbedo = IBLSheenBRDF( geometryNormal, geometryViewDir, material.sheenRoughness );
		float sheenEnergyComp = 1.0 - max3( material.sheenColor ) * sheenAlbedo;
		diffuse *= sheenEnergyComp;
	#endif
	reflectedLight.indirectDiffuse += diffuse;
}
void RE_IndirectSpecular_Physical( const in vec3 radiance, const in vec3 irradiance, const in vec3 clearcoatRadiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight) {
	#ifdef USE_CLEARCOAT
		clearcoatSpecularIndirect += clearcoatRadiance * EnvironmentBRDF( geometryClearcoatNormal, geometryViewDir, material.clearcoatF0, material.clearcoatF90, material.clearcoatRoughness );
	#endif
	#ifdef USE_SHEEN
		sheenSpecularIndirect += irradiance * material.sheenColor * IBLSheenBRDF( geometryNormal, geometryViewDir, material.sheenRoughness ) * RECIPROCAL_PI;
 	#endif
	vec3 singleScatteringDielectric = vec3( 0.0 );
	vec3 multiScatteringDielectric = vec3( 0.0 );
	vec3 singleScatteringMetallic = vec3( 0.0 );
	vec3 multiScatteringMetallic = vec3( 0.0 );
	#ifdef USE_IRIDESCENCE
		computeMultiscatteringIridescence( geometryNormal, geometryViewDir, material.specularColor, material.specularF90, material.iridescence, material.iridescenceFresnelDielectric, material.roughness, singleScatteringDielectric, multiScatteringDielectric );
		computeMultiscatteringIridescence( geometryNormal, geometryViewDir, material.diffuseColor, material.specularF90, material.iridescence, material.iridescenceFresnelMetallic, material.roughness, singleScatteringMetallic, multiScatteringMetallic );
	#else
		computeMultiscattering( geometryNormal, geometryViewDir, material.specularColor, material.specularF90, material.roughness, singleScatteringDielectric, multiScatteringDielectric );
		computeMultiscattering( geometryNormal, geometryViewDir, material.diffuseColor, material.specularF90, material.roughness, singleScatteringMetallic, multiScatteringMetallic );
	#endif
	vec3 singleScattering = mix( singleScatteringDielectric, singleScatteringMetallic, material.metalness );
	vec3 multiScattering = mix( multiScatteringDielectric, multiScatteringMetallic, material.metalness );
	vec3 totalScatteringDielectric = singleScatteringDielectric + multiScatteringDielectric;
	vec3 diffuse = material.diffuseContribution * ( 1.0 - totalScatteringDielectric );
	vec3 cosineWeightedIrradiance = irradiance * RECIPROCAL_PI;
	vec3 indirectSpecular = radiance * singleScattering;
	indirectSpecular += multiScattering * cosineWeightedIrradiance;
	vec3 indirectDiffuse = diffuse * cosineWeightedIrradiance;
	#ifdef USE_SHEEN
		float sheenAlbedo = IBLSheenBRDF( geometryNormal, geometryViewDir, material.sheenRoughness );
		float sheenEnergyComp = 1.0 - max3( material.sheenColor ) * sheenAlbedo;
		indirectSpecular *= sheenEnergyComp;
		indirectDiffuse *= sheenEnergyComp;
	#endif
	reflectedLight.indirectSpecular += indirectSpecular;
	reflectedLight.indirectDiffuse += indirectDiffuse;
}
#define RE_Direct				RE_Direct_Physical
#define RE_Direct_RectArea		RE_Direct_RectArea_Physical
#define RE_IndirectDiffuse		RE_IndirectDiffuse_Physical
#define RE_IndirectSpecular		RE_IndirectSpecular_Physical
float computeSpecularOcclusion( const in float dotNV, const in float ambientOcclusion, const in float roughness ) {
	return saturate( pow( dotNV + ambientOcclusion, exp2( - 16.0 * roughness - 1.0 ) ) - 1.0 + ambientOcclusion );
}`,b0=`
vec3 geometryPosition = - vViewPosition;
vec3 geometryNormal = normal;
vec3 geometryViewDir = ( isOrthographic ) ? vec3( 0, 0, 1 ) : normalize( vViewPosition );
vec3 geometryClearcoatNormal = vec3( 0.0 );
#ifdef USE_CLEARCOAT
	geometryClearcoatNormal = clearcoatNormal;
#endif
#ifdef USE_IRIDESCENCE
	float dotNVi = saturate( dot( normal, geometryViewDir ) );
	if ( material.iridescenceThickness == 0.0 ) {
		material.iridescence = 0.0;
	} else {
		material.iridescence = saturate( material.iridescence );
	}
	if ( material.iridescence > 0.0 ) {
		material.iridescenceFresnelDielectric = evalIridescence( 1.0, material.iridescenceIOR, dotNVi, material.iridescenceThickness, material.specularColor );
		material.iridescenceFresnelMetallic = evalIridescence( 1.0, material.iridescenceIOR, dotNVi, material.iridescenceThickness, material.diffuseColor );
		material.iridescenceFresnel = mix( material.iridescenceFresnelDielectric, material.iridescenceFresnelMetallic, material.metalness );
		material.iridescenceF0 = Schlick_to_F0( material.iridescenceFresnel, 1.0, dotNVi );
	}
#endif
IncidentLight directLight;
#if ( NUM_POINT_LIGHTS > 0 ) && defined( RE_Direct )
	PointLight pointLight;
	#if defined( USE_SHADOWMAP ) && NUM_POINT_LIGHT_SHADOWS > 0
	PointLightShadow pointLightShadow;
	#endif
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_POINT_LIGHTS; i ++ ) {
		pointLight = pointLights[ i ];
		getPointLightInfo( pointLight, geometryPosition, directLight );
		#if defined( USE_SHADOWMAP ) && ( UNROLLED_LOOP_INDEX < NUM_POINT_LIGHT_SHADOWS ) && ( defined( SHADOWMAP_TYPE_PCF ) || defined( SHADOWMAP_TYPE_BASIC ) )
		pointLightShadow = pointLightShadows[ i ];
		directLight.color *= ( directLight.visible && receiveShadow ) ? getPointShadow( pointShadowMap[ i ], pointLightShadow.shadowMapSize, pointLightShadow.shadowIntensity, pointLightShadow.shadowBias, pointLightShadow.shadowRadius, vPointShadowCoord[ i ], pointLightShadow.shadowCameraNear, pointLightShadow.shadowCameraFar ) : 1.0;
		#endif
		RE_Direct( directLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if ( NUM_SPOT_LIGHTS > 0 ) && defined( RE_Direct )
	SpotLight spotLight;
	vec4 spotColor;
	vec3 spotLightCoord;
	bool inSpotLightMap;
	#if defined( USE_SHADOWMAP ) && NUM_SPOT_LIGHT_SHADOWS > 0
	SpotLightShadow spotLightShadow;
	#endif
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SPOT_LIGHTS; i ++ ) {
		spotLight = spotLights[ i ];
		getSpotLightInfo( spotLight, geometryPosition, directLight );
		#if ( UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS_WITH_MAPS )
		#define SPOT_LIGHT_MAP_INDEX UNROLLED_LOOP_INDEX
		#elif ( UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS )
		#define SPOT_LIGHT_MAP_INDEX NUM_SPOT_LIGHT_MAPS
		#else
		#define SPOT_LIGHT_MAP_INDEX ( UNROLLED_LOOP_INDEX - NUM_SPOT_LIGHT_SHADOWS + NUM_SPOT_LIGHT_SHADOWS_WITH_MAPS )
		#endif
		#if ( SPOT_LIGHT_MAP_INDEX < NUM_SPOT_LIGHT_MAPS )
			spotLightCoord = vSpotLightCoord[ i ].xyz / vSpotLightCoord[ i ].w;
			inSpotLightMap = all( lessThan( abs( spotLightCoord * 2. - 1. ), vec3( 1.0 ) ) );
			spotColor = texture2D( spotLightMap[ SPOT_LIGHT_MAP_INDEX ], spotLightCoord.xy );
			directLight.color = inSpotLightMap ? directLight.color * spotColor.rgb : directLight.color;
		#endif
		#undef SPOT_LIGHT_MAP_INDEX
		#if defined( USE_SHADOWMAP ) && ( UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS )
		spotLightShadow = spotLightShadows[ i ];
		directLight.color *= ( directLight.visible && receiveShadow ) ? getShadow( spotShadowMap[ i ], spotLightShadow.shadowMapSize, spotLightShadow.shadowIntensity, spotLightShadow.shadowBias, spotLightShadow.shadowRadius, vSpotLightCoord[ i ] ) : 1.0;
		#endif
		RE_Direct( directLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if ( NUM_DIR_LIGHTS > 0 ) && defined( RE_Direct )
	DirectionalLight directionalLight;
	#if defined( USE_SHADOWMAP ) && NUM_DIR_LIGHT_SHADOWS > 0
	DirectionalLightShadow directionalLightShadow;
	#endif
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_DIR_LIGHTS; i ++ ) {
		directionalLight = directionalLights[ i ];
		getDirectionalLightInfo( directionalLight, directLight );
		#if defined( USE_SHADOWMAP ) && ( UNROLLED_LOOP_INDEX < NUM_DIR_LIGHT_SHADOWS )
		directionalLightShadow = directionalLightShadows[ i ];
		directLight.color *= ( directLight.visible && receiveShadow ) ? getShadow( directionalShadowMap[ i ], directionalLightShadow.shadowMapSize, directionalLightShadow.shadowIntensity, directionalLightShadow.shadowBias, directionalLightShadow.shadowRadius, vDirectionalShadowCoord[ i ] ) : 1.0;
		#endif
		RE_Direct( directLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if ( NUM_RECT_AREA_LIGHTS > 0 ) && defined( RE_Direct_RectArea )
	RectAreaLight rectAreaLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_RECT_AREA_LIGHTS; i ++ ) {
		rectAreaLight = rectAreaLights[ i ];
		RE_Direct_RectArea( rectAreaLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if defined( RE_IndirectDiffuse )
	vec3 iblIrradiance = vec3( 0.0 );
	vec3 irradiance = getAmbientLightIrradiance( ambientLightColor );
	#if defined( USE_LIGHT_PROBES )
		irradiance += getLightProbeIrradiance( lightProbe, geometryNormal );
	#endif
	#if ( NUM_HEMI_LIGHTS > 0 )
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_HEMI_LIGHTS; i ++ ) {
			irradiance += getHemisphereLightIrradiance( hemisphereLights[ i ], geometryNormal );
		}
		#pragma unroll_loop_end
	#endif
	#ifdef USE_LIGHT_PROBES_GRID
		vec3 probeWorldPos = ( ( vec4( geometryPosition, 1.0 ) - viewMatrix[ 3 ] ) * viewMatrix ).xyz;
		vec3 probeWorldNormal = transformNormalByInverseViewMatrix( geometryNormal, viewMatrix );
		irradiance += getLightProbeGridIrradiance( probeWorldPos, probeWorldNormal );
	#endif
#endif
#if defined( RE_IndirectSpecular )
	vec3 radiance = vec3( 0.0 );
	vec3 clearcoatRadiance = vec3( 0.0 );
#endif`,S0=`#if defined( RE_IndirectDiffuse )
	#ifdef USE_LIGHTMAP
		vec4 lightMapTexel = texture2D( lightMap, vLightMapUv );
		vec3 lightMapIrradiance = lightMapTexel.rgb * lightMapIntensity;
		irradiance += lightMapIrradiance;
	#endif
	#if defined( USE_ENVMAP ) && defined( ENVMAP_TYPE_CUBE_UV )
		#if defined( STANDARD ) || defined( LAMBERT ) || defined( PHONG )
			iblIrradiance += getIBLIrradiance( geometryNormal );
		#endif
	#endif
#endif
#if defined( USE_ENVMAP ) && defined( RE_IndirectSpecular )
	#ifdef USE_ANISOTROPY
		radiance += getIBLAnisotropyRadiance( geometryViewDir, geometryNormal, material.roughness, material.anisotropyB, material.anisotropy );
	#else
		radiance += getIBLRadiance( geometryViewDir, geometryNormal, material.roughness );
	#endif
	#ifdef USE_CLEARCOAT
		clearcoatRadiance += getIBLRadiance( geometryViewDir, geometryClearcoatNormal, material.clearcoatRoughness );
	#endif
#endif`,M0=`#if defined( RE_IndirectDiffuse )
	#if defined( LAMBERT ) || defined( PHONG )
		irradiance += iblIrradiance;
	#endif
	RE_IndirectDiffuse( irradiance, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
#endif
#if defined( RE_IndirectSpecular )
	RE_IndirectSpecular( radiance, iblIrradiance, clearcoatRadiance, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
#endif`,w0=`#ifdef USE_LIGHT_PROBES_GRID
uniform highp sampler3D probesSH;
uniform vec3 probesMin;
uniform vec3 probesMax;
uniform vec3 probesResolution;
vec3 getLightProbeGridIrradiance( vec3 worldPos, vec3 worldNormal ) {
	vec3 res = probesResolution;
	vec3 gridRange = probesMax - probesMin;
	vec3 resMinusOne = res - 1.0;
	vec3 probeSpacing = gridRange / resMinusOne;
	vec3 samplePos = worldPos + worldNormal * probeSpacing * 0.5;
	vec3 uvw = clamp( ( samplePos - probesMin ) / gridRange, 0.0, 1.0 );
	uvw = uvw * resMinusOne / res + 0.5 / res;
	float nz          = res.z;
	float paddedSlices = nz + 2.0;
	float atlasDepth  = 7.0 * paddedSlices;
	float uvZBase     = uvw.z * nz + 1.0;
	vec4 s0 = texture( probesSH, vec3( uvw.xy, ( uvZBase                       ) / atlasDepth ) );
	vec4 s1 = texture( probesSH, vec3( uvw.xy, ( uvZBase +       paddedSlices   ) / atlasDepth ) );
	vec4 s2 = texture( probesSH, vec3( uvw.xy, ( uvZBase + 2.0 * paddedSlices   ) / atlasDepth ) );
	vec4 s3 = texture( probesSH, vec3( uvw.xy, ( uvZBase + 3.0 * paddedSlices   ) / atlasDepth ) );
	vec4 s4 = texture( probesSH, vec3( uvw.xy, ( uvZBase + 4.0 * paddedSlices   ) / atlasDepth ) );
	vec4 s5 = texture( probesSH, vec3( uvw.xy, ( uvZBase + 5.0 * paddedSlices   ) / atlasDepth ) );
	vec4 s6 = texture( probesSH, vec3( uvw.xy, ( uvZBase + 6.0 * paddedSlices   ) / atlasDepth ) );
	vec3 c0 = s0.xyz;
	vec3 c1 = vec3( s0.w, s1.xy );
	vec3 c2 = vec3( s1.zw, s2.x );
	vec3 c3 = s2.yzw;
	vec3 c4 = s3.xyz;
	vec3 c5 = vec3( s3.w, s4.xy );
	vec3 c6 = vec3( s4.zw, s5.x );
	vec3 c7 = s5.yzw;
	vec3 c8 = s6.xyz;
	float x = worldNormal.x, y = worldNormal.y, z = worldNormal.z;
	vec3 result = c0 * 0.886227;
	result += c1 * 2.0 * 0.511664 * y;
	result += c2 * 2.0 * 0.511664 * z;
	result += c3 * 2.0 * 0.511664 * x;
	result += c4 * 2.0 * 0.429043 * x * y;
	result += c5 * 2.0 * 0.429043 * y * z;
	result += c6 * ( 0.743125 * z * z - 0.247708 );
	result += c7 * 2.0 * 0.429043 * x * z;
	result += c8 * 0.429043 * ( x * x - y * y );
	return max( result, vec3( 0.0 ) );
}
#endif`,E0=`#if defined( USE_LOGARITHMIC_DEPTH_BUFFER )
	gl_FragDepth = vIsPerspective == 0.0 ? gl_FragCoord.z : log2( vFragDepth ) * logDepthBufFC * 0.5;
#endif`,T0=`#if defined( USE_LOGARITHMIC_DEPTH_BUFFER )
	uniform float logDepthBufFC;
	varying float vFragDepth;
	varying float vIsPerspective;
#endif`,A0=`#ifdef USE_LOGARITHMIC_DEPTH_BUFFER
	varying float vFragDepth;
	varying float vIsPerspective;
#endif`,R0=`#ifdef USE_LOGARITHMIC_DEPTH_BUFFER
	vFragDepth = 1.0 + gl_Position.w;
	vIsPerspective = float( isPerspectiveMatrix( projectionMatrix ) );
#endif`,C0=`#ifdef USE_MAP
	vec4 sampledDiffuseColor = texture2D( map, vMapUv );
	#ifdef DECODE_VIDEO_TEXTURE
		sampledDiffuseColor = sRGBTransferEOTF( sampledDiffuseColor );
	#endif
	diffuseColor *= sampledDiffuseColor;
#endif`,P0=`#ifdef USE_MAP
	uniform sampler2D map;
#endif`,I0=`#if defined( USE_MAP ) || defined( USE_ALPHAMAP )
	#if defined( USE_POINTS_UV )
		vec2 uv = vUv;
	#else
		vec2 uv = ( uvTransform * vec3( gl_PointCoord.x, 1.0 - gl_PointCoord.y, 1 ) ).xy;
	#endif
#endif
#ifdef USE_MAP
	diffuseColor *= texture2D( map, uv );
#endif
#ifdef USE_ALPHAMAP
	diffuseColor.a *= texture2D( alphaMap, uv ).g;
#endif`,L0=`#if defined( USE_POINTS_UV )
	varying vec2 vUv;
#else
	#if defined( USE_MAP ) || defined( USE_ALPHAMAP )
		uniform mat3 uvTransform;
	#endif
#endif
#ifdef USE_MAP
	uniform sampler2D map;
#endif
#ifdef USE_ALPHAMAP
	uniform sampler2D alphaMap;
#endif`,N0=`float metalnessFactor = metalness;
#ifdef USE_METALNESSMAP
	vec4 texelMetalness = texture2D( metalnessMap, vMetalnessMapUv );
	metalnessFactor *= texelMetalness.b;
#endif`,D0=`#ifdef USE_METALNESSMAP
	uniform sampler2D metalnessMap;
#endif`,U0=`#ifdef USE_INSTANCING_MORPH
	float morphTargetInfluences[ MORPHTARGETS_COUNT ];
	float morphTargetBaseInfluence = texelFetch( morphTexture, ivec2( 0, gl_InstanceID ), 0 ).r;
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		morphTargetInfluences[i] =  texelFetch( morphTexture, ivec2( i + 1, gl_InstanceID ), 0 ).r;
	}
#endif`,F0=`#if defined( USE_MORPHCOLORS )
	vColor *= morphTargetBaseInfluence;
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		#if defined( USE_COLOR_ALPHA )
			if ( morphTargetInfluences[ i ] != 0.0 ) vColor += getMorph( gl_VertexID, i, 2 ) * morphTargetInfluences[ i ];
		#elif defined( USE_COLOR )
			if ( morphTargetInfluences[ i ] != 0.0 ) vColor += getMorph( gl_VertexID, i, 2 ).rgb * morphTargetInfluences[ i ];
		#endif
	}
#endif`,O0=`#ifdef USE_MORPHNORMALS
	objectNormal *= morphTargetBaseInfluence;
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		if ( morphTargetInfluences[ i ] != 0.0 ) objectNormal += getMorph( gl_VertexID, i, 1 ).xyz * morphTargetInfluences[ i ];
	}
#endif`,B0=`#ifdef USE_MORPHTARGETS
	#ifndef USE_INSTANCING_MORPH
		uniform float morphTargetBaseInfluence;
		uniform float morphTargetInfluences[ MORPHTARGETS_COUNT ];
	#endif
	uniform sampler2DArray morphTargetsTexture;
	uniform ivec2 morphTargetsTextureSize;
	vec4 getMorph( const in int vertexIndex, const in int morphTargetIndex, const in int offset ) {
		int texelIndex = vertexIndex * MORPHTARGETS_TEXTURE_STRIDE + offset;
		int y = texelIndex / morphTargetsTextureSize.x;
		int x = texelIndex - y * morphTargetsTextureSize.x;
		ivec3 morphUV = ivec3( x, y, morphTargetIndex );
		return texelFetch( morphTargetsTexture, morphUV, 0 );
	}
#endif`,z0=`#ifdef USE_MORPHTARGETS
	transformed *= morphTargetBaseInfluence;
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		if ( morphTargetInfluences[ i ] != 0.0 ) transformed += getMorph( gl_VertexID, i, 0 ).xyz * morphTargetInfluences[ i ];
	}
#endif`,k0=`float faceDirection = gl_FrontFacing ? 1.0 : - 1.0;
#ifdef FLAT_SHADED
	vec3 fdx = dFdx( vViewPosition );
	vec3 fdy = dFdy( vViewPosition );
	vec3 normal = normalize( cross( fdx, fdy ) );
#else
	vec3 normal = normalize( vNormal );
	#ifdef DOUBLE_SIDED
		normal *= faceDirection;
	#endif
#endif
#if defined( USE_NORMALMAP_TANGENTSPACE ) || defined( USE_CLEARCOAT_NORMALMAP ) || defined( USE_ANISOTROPY )
	#ifdef USE_TANGENT
		mat3 tbn = mat3( normalize( vTangent ), normalize( vBitangent ), normal );
	#else
		mat3 tbn = getTangentFrame( - vViewPosition, normal,
		#if defined( USE_NORMALMAP )
			vNormalMapUv
		#elif defined( USE_CLEARCOAT_NORMALMAP )
			vClearcoatNormalMapUv
		#else
			vUv
		#endif
		);
	#endif
	#ifdef DOUBLE_SIDED
		tbn[0] *= faceDirection;
		tbn[1] *= faceDirection;
	#endif
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	#ifdef USE_TANGENT
		mat3 tbn2 = mat3( normalize( vTangent ), normalize( vBitangent ), normal );
	#else
		mat3 tbn2 = getTangentFrame( - vViewPosition, normal, vClearcoatNormalMapUv );
	#endif
	#ifdef DOUBLE_SIDED
		tbn2[0] *= faceDirection;
		tbn2[1] *= faceDirection;
	#endif
#endif
vec3 nonPerturbedNormal = normal;`,G0=`#ifdef USE_NORMALMAP_OBJECTSPACE
	normal = texture2D( normalMap, vNormalMapUv ).xyz * 2.0 - 1.0;
	#ifdef FLIP_SIDED
		normal = - normal;
	#endif
	#ifdef DOUBLE_SIDED
		normal = normal * faceDirection;
	#endif
	normal = normalize( normalMatrix * normal );
#elif defined( USE_NORMALMAP_TANGENTSPACE )
	vec3 mapN = texture2D( normalMap, vNormalMapUv ).xyz * 2.0 - 1.0;
	#if defined( USE_PACKED_NORMALMAP )
		mapN = vec3( mapN.xy, sqrt( saturate( 1.0 - dot( mapN.xy, mapN.xy ) ) ) );
	#endif
	mapN.xy *= normalScale;
	normal = normalize( tbn * mapN );
#elif defined( USE_BUMPMAP )
	normal = perturbNormalArb( - vViewPosition, normal, dHdxy_fwd(), faceDirection );
#endif`,H0=`#ifndef FLAT_SHADED
	varying vec3 vNormal;
	#ifdef USE_TANGENT
		varying vec3 vTangent;
		varying vec3 vBitangent;
	#endif
#endif`,V0=`#ifndef FLAT_SHADED
	varying vec3 vNormal;
	#ifdef USE_TANGENT
		varying vec3 vTangent;
		varying vec3 vBitangent;
	#endif
#endif`,W0=`#ifndef FLAT_SHADED
	vNormal = normalize( transformedNormal );
	#ifdef USE_TANGENT
		vTangent = normalize( transformedTangent );
		vBitangent = normalize( cross( vNormal, vTangent ) * tangent.w );
		#ifdef FLIP_SIDED
			vBitangent = - vBitangent;
		#endif
	#endif
#endif`,X0=`#ifdef USE_NORMALMAP
	uniform sampler2D normalMap;
	uniform vec2 normalScale;
#endif
#ifdef USE_NORMALMAP_OBJECTSPACE
	uniform mat3 normalMatrix;
#endif
#if ! defined ( USE_TANGENT ) && ( defined ( USE_NORMALMAP_TANGENTSPACE ) || defined ( USE_CLEARCOAT_NORMALMAP ) || defined( USE_ANISOTROPY ) )
	mat3 getTangentFrame( vec3 eye_pos, vec3 surf_norm, vec2 uv ) {
		vec3 q0 = dFdx( eye_pos.xyz );
		vec3 q1 = dFdy( eye_pos.xyz );
		vec2 st0 = dFdx( uv.st );
		vec2 st1 = dFdy( uv.st );
		vec3 N = surf_norm;
		vec3 q1perp = cross( q1, N );
		vec3 q0perp = cross( N, q0 );
		vec3 T = q1perp * st0.x + q0perp * st1.x;
		vec3 B = q1perp * st0.y + q0perp * st1.y;
		float det = max( dot( T, T ), dot( B, B ) );
		float scale = ( det == 0.0 ) ? 0.0 : inversesqrt( det );
		return mat3( T * scale, B * scale, N );
	}
#endif`,q0=`#ifdef USE_CLEARCOAT
	vec3 clearcoatNormal = nonPerturbedNormal;
#endif`,Y0=`#ifdef USE_CLEARCOAT_NORMALMAP
	vec3 clearcoatMapN = texture2D( clearcoatNormalMap, vClearcoatNormalMapUv ).xyz * 2.0 - 1.0;
	clearcoatMapN.xy *= clearcoatNormalScale;
	clearcoatNormal = normalize( tbn2 * clearcoatMapN );
#endif`,Z0=`#ifdef USE_CLEARCOATMAP
	uniform sampler2D clearcoatMap;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	uniform sampler2D clearcoatNormalMap;
	uniform vec2 clearcoatNormalScale;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	uniform sampler2D clearcoatRoughnessMap;
#endif`,$0=`#ifdef USE_IRIDESCENCEMAP
	uniform sampler2D iridescenceMap;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	uniform sampler2D iridescenceThicknessMap;
#endif`,J0=`#ifdef OPAQUE
diffuseColor.a = 1.0;
#endif
#ifdef USE_TRANSMISSION
diffuseColor.a *= material.transmissionAlpha;
#endif
gl_FragColor = vec4( outgoingLight, diffuseColor.a );`,K0=`vec3 packNormalToRGB( const in vec3 normal ) {
	return normalize( normal ) * 0.5 + 0.5;
}
vec3 unpackRGBToNormal( const in vec3 rgb ) {
	return 2.0 * rgb.xyz - 1.0;
}
const float PackUpscale = 256. / 255.;const float UnpackDownscale = 255. / 256.;const float ShiftRight8 = 1. / 256.;
const float Inv255 = 1. / 255.;
const vec4 PackFactors = vec4( 1.0, 256.0, 256.0 * 256.0, 256.0 * 256.0 * 256.0 );
const vec2 UnpackFactors2 = vec2( UnpackDownscale, 1.0 / PackFactors.g );
const vec3 UnpackFactors3 = vec3( UnpackDownscale / PackFactors.rg, 1.0 / PackFactors.b );
const vec4 UnpackFactors4 = vec4( UnpackDownscale / PackFactors.rgb, 1.0 / PackFactors.a );
vec4 packDepthToRGBA( const in float v ) {
	if( v <= 0.0 )
		return vec4( 0., 0., 0., 0. );
	if( v >= 1.0 )
		return vec4( 1., 1., 1., 1. );
	float vuf;
	float af = modf( v * PackFactors.a, vuf );
	float bf = modf( vuf * ShiftRight8, vuf );
	float gf = modf( vuf * ShiftRight8, vuf );
	return vec4( vuf * Inv255, gf * PackUpscale, bf * PackUpscale, af );
}
vec3 packDepthToRGB( const in float v ) {
	if( v <= 0.0 )
		return vec3( 0., 0., 0. );
	if( v >= 1.0 )
		return vec3( 1., 1., 1. );
	float vuf;
	float bf = modf( v * PackFactors.b, vuf );
	float gf = modf( vuf * ShiftRight8, vuf );
	return vec3( vuf * Inv255, gf * PackUpscale, bf );
}
vec2 packDepthToRG( const in float v ) {
	if( v <= 0.0 )
		return vec2( 0., 0. );
	if( v >= 1.0 )
		return vec2( 1., 1. );
	float vuf;
	float gf = modf( v * 256., vuf );
	return vec2( vuf * Inv255, gf );
}
float unpackRGBAToDepth( const in vec4 v ) {
	return dot( v, UnpackFactors4 );
}
float unpackRGBToDepth( const in vec3 v ) {
	return dot( v, UnpackFactors3 );
}
float unpackRGToDepth( const in vec2 v ) {
	return v.r * UnpackFactors2.r + v.g * UnpackFactors2.g;
}
vec4 pack2HalfToRGBA( const in vec2 v ) {
	vec4 r = vec4( v.x, fract( v.x * 255.0 ), v.y, fract( v.y * 255.0 ) );
	return vec4( r.x - r.y / 255.0, r.y, r.z - r.w / 255.0, r.w );
}
vec2 unpackRGBATo2Half( const in vec4 v ) {
	return vec2( v.x + ( v.y / 255.0 ), v.z + ( v.w / 255.0 ) );
}
float viewZToOrthographicDepth( const in float viewZ, const in float near, const in float far ) {
	return ( viewZ + near ) / ( near - far );
}
float orthographicDepthToViewZ( const in float depth, const in float near, const in float far ) {
	#ifdef USE_REVERSED_DEPTH_BUFFER
	
		return depth * ( far - near ) - far;
	#else
		return depth * ( near - far ) - near;
	#endif
}
float viewZToPerspectiveDepth( const in float viewZ, const in float near, const in float far ) {
	return ( ( near + viewZ ) * far ) / ( ( far - near ) * viewZ );
}
float perspectiveDepthToViewZ( const in float depth, const in float near, const in float far ) {
	
	#ifdef USE_REVERSED_DEPTH_BUFFER
		return ( near * far ) / ( ( near - far ) * depth - near );
	#else
		return ( near * far ) / ( ( far - near ) * depth - far );
	#endif
}`,j0=`#ifdef PREMULTIPLIED_ALPHA
	gl_FragColor.rgb *= gl_FragColor.a;
#endif`,Q0=`vec4 mvPosition = vec4( transformed, 1.0 );
#ifdef USE_BATCHING
	mvPosition = batchingMatrix * mvPosition;
#endif
#ifdef USE_INSTANCING
	mvPosition = instanceMatrix * mvPosition;
#endif
mvPosition = modelViewMatrix * mvPosition;
gl_Position = projectionMatrix * mvPosition;`,tm=`#ifdef DITHERING
	gl_FragColor.rgb = dithering( gl_FragColor.rgb );
#endif`,em=`#ifdef DITHERING
	vec3 dithering( vec3 color ) {
		float grid_position = rand( gl_FragCoord.xy );
		vec3 dither_shift_RGB = vec3( 0.25 / 255.0, -0.25 / 255.0, 0.25 / 255.0 );
		dither_shift_RGB = mix( 2.0 * dither_shift_RGB, -2.0 * dither_shift_RGB, grid_position );
		return color + dither_shift_RGB;
	}
#endif`,im=`float roughnessFactor = roughness;
#ifdef USE_ROUGHNESSMAP
	vec4 texelRoughness = texture2D( roughnessMap, vRoughnessMapUv );
	roughnessFactor *= texelRoughness.g;
#endif`,nm=`#ifdef USE_ROUGHNESSMAP
	uniform sampler2D roughnessMap;
#endif`,sm=`#if NUM_SPOT_LIGHT_COORDS > 0
	varying vec4 vSpotLightCoord[ NUM_SPOT_LIGHT_COORDS ];
#endif
#if NUM_SPOT_LIGHT_MAPS > 0
	uniform sampler2D spotLightMap[ NUM_SPOT_LIGHT_MAPS ];
#endif
#ifdef USE_SHADOWMAP
	#if NUM_DIR_LIGHT_SHADOWS > 0
		#if defined( SHADOWMAP_TYPE_PCF )
			uniform sampler2DShadow directionalShadowMap[ NUM_DIR_LIGHT_SHADOWS ];
		#else
			uniform sampler2D directionalShadowMap[ NUM_DIR_LIGHT_SHADOWS ];
		#endif
		varying vec4 vDirectionalShadowCoord[ NUM_DIR_LIGHT_SHADOWS ];
		struct DirectionalLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform DirectionalLightShadow directionalLightShadows[ NUM_DIR_LIGHT_SHADOWS ];
	#endif
	#if NUM_SPOT_LIGHT_SHADOWS > 0
		#if defined( SHADOWMAP_TYPE_PCF )
			uniform sampler2DShadow spotShadowMap[ NUM_SPOT_LIGHT_SHADOWS ];
		#else
			uniform sampler2D spotShadowMap[ NUM_SPOT_LIGHT_SHADOWS ];
		#endif
		struct SpotLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform SpotLightShadow spotLightShadows[ NUM_SPOT_LIGHT_SHADOWS ];
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
		#if defined( SHADOWMAP_TYPE_PCF )
			uniform samplerCubeShadow pointShadowMap[ NUM_POINT_LIGHT_SHADOWS ];
		#elif defined( SHADOWMAP_TYPE_BASIC )
			uniform samplerCube pointShadowMap[ NUM_POINT_LIGHT_SHADOWS ];
		#endif
		varying vec4 vPointShadowCoord[ NUM_POINT_LIGHT_SHADOWS ];
		struct PointLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
			float shadowCameraNear;
			float shadowCameraFar;
		};
		uniform PointLightShadow pointLightShadows[ NUM_POINT_LIGHT_SHADOWS ];
	#endif
	#if defined( SHADOWMAP_TYPE_PCF )
		float interleavedGradientNoise( vec2 position ) {
			return fract( 52.9829189 * fract( dot( position, vec2( 0.06711056, 0.00583715 ) ) ) );
		}
		vec2 vogelDiskSample( int sampleIndex, int samplesCount, float phi ) {
			const float goldenAngle = 2.399963229728653;
			float r = sqrt( ( float( sampleIndex ) + 0.5 ) / float( samplesCount ) );
			float theta = float( sampleIndex ) * goldenAngle + phi;
			return vec2( cos( theta ), sin( theta ) ) * r;
		}
	#endif
	#if defined( SHADOWMAP_TYPE_PCF )
		float getShadow( sampler2DShadow shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord ) {
			float shadow = 1.0;
			shadowCoord.xyz /= shadowCoord.w;
			shadowCoord.z += shadowBias;
			bool inFrustum = shadowCoord.x >= 0.0 && shadowCoord.x <= 1.0 && shadowCoord.y >= 0.0 && shadowCoord.y <= 1.0;
			bool frustumTest = inFrustum && shadowCoord.z <= 1.0;
			if ( frustumTest ) {
				vec2 texelSize = vec2( 1.0 ) / shadowMapSize;
				float radius = shadowRadius * texelSize.x;
				float phi = interleavedGradientNoise( gl_FragCoord.xy ) * PI2;
				shadow = (
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 0, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 1, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 2, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 3, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 4, 5, phi ) * radius, shadowCoord.z ) )
				) * 0.2;
			}
			return mix( 1.0, shadow, shadowIntensity );
		}
	#elif defined( SHADOWMAP_TYPE_VSM )
		float getShadow( sampler2D shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord ) {
			float shadow = 1.0;
			shadowCoord.xyz /= shadowCoord.w;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				shadowCoord.z -= shadowBias;
			#else
				shadowCoord.z += shadowBias;
			#endif
			bool inFrustum = shadowCoord.x >= 0.0 && shadowCoord.x <= 1.0 && shadowCoord.y >= 0.0 && shadowCoord.y <= 1.0;
			bool frustumTest = inFrustum && shadowCoord.z <= 1.0;
			if ( frustumTest ) {
				vec2 distribution = texture2D( shadowMap, shadowCoord.xy ).rg;
				float mean = distribution.x;
				float variance = distribution.y * distribution.y;
				#ifdef USE_REVERSED_DEPTH_BUFFER
					float hard_shadow = step( mean, shadowCoord.z );
				#else
					float hard_shadow = step( shadowCoord.z, mean );
				#endif
				
				if ( hard_shadow == 1.0 ) {
					shadow = 1.0;
				} else {
					variance = max( variance, 0.0000001 );
					float d = shadowCoord.z - mean;
					float p_max = variance / ( variance + d * d );
					p_max = clamp( ( p_max - 0.3 ) / 0.65, 0.0, 1.0 );
					shadow = max( hard_shadow, p_max );
				}
			}
			return mix( 1.0, shadow, shadowIntensity );
		}
	#else
		float getShadow( sampler2D shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord ) {
			float shadow = 1.0;
			shadowCoord.xyz /= shadowCoord.w;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				shadowCoord.z -= shadowBias;
			#else
				shadowCoord.z += shadowBias;
			#endif
			bool inFrustum = shadowCoord.x >= 0.0 && shadowCoord.x <= 1.0 && shadowCoord.y >= 0.0 && shadowCoord.y <= 1.0;
			bool frustumTest = inFrustum && shadowCoord.z <= 1.0;
			if ( frustumTest ) {
				float depth = texture2D( shadowMap, shadowCoord.xy ).r;
				#ifdef USE_REVERSED_DEPTH_BUFFER
					shadow = step( depth, shadowCoord.z );
				#else
					shadow = step( shadowCoord.z, depth );
				#endif
			}
			return mix( 1.0, shadow, shadowIntensity );
		}
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
	#if defined( SHADOWMAP_TYPE_PCF )
	float getPointShadow( samplerCubeShadow shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord, float shadowCameraNear, float shadowCameraFar ) {
		float shadow = 1.0;
		vec3 lightToPosition = shadowCoord.xyz;
		vec3 bd3D = normalize( lightToPosition );
		vec3 absVec = abs( lightToPosition );
		float viewSpaceZ = max( max( absVec.x, absVec.y ), absVec.z );
		if ( viewSpaceZ - shadowCameraFar <= 0.0 && viewSpaceZ - shadowCameraNear >= 0.0 ) {
			#ifdef USE_REVERSED_DEPTH_BUFFER
				float dp = ( shadowCameraNear * ( shadowCameraFar - viewSpaceZ ) ) / ( viewSpaceZ * ( shadowCameraFar - shadowCameraNear ) );
				dp -= shadowBias;
			#else
				float dp = ( shadowCameraFar * ( viewSpaceZ - shadowCameraNear ) ) / ( viewSpaceZ * ( shadowCameraFar - shadowCameraNear ) );
				dp += shadowBias;
			#endif
			float texelSize = shadowRadius / shadowMapSize.x;
			vec3 absDir = abs( bd3D );
			vec3 tangent = absDir.x > absDir.z ? vec3( 0.0, 1.0, 0.0 ) : vec3( 1.0, 0.0, 0.0 );
			tangent = normalize( cross( bd3D, tangent ) );
			vec3 bitangent = cross( bd3D, tangent );
			float phi = interleavedGradientNoise( gl_FragCoord.xy ) * PI2;
			vec2 sample0 = vogelDiskSample( 0, 5, phi );
			vec2 sample1 = vogelDiskSample( 1, 5, phi );
			vec2 sample2 = vogelDiskSample( 2, 5, phi );
			vec2 sample3 = vogelDiskSample( 3, 5, phi );
			vec2 sample4 = vogelDiskSample( 4, 5, phi );
			shadow = (
				texture( shadowMap, vec4( bd3D + ( tangent * sample0.x + bitangent * sample0.y ) * texelSize, dp ) ) +
				texture( shadowMap, vec4( bd3D + ( tangent * sample1.x + bitangent * sample1.y ) * texelSize, dp ) ) +
				texture( shadowMap, vec4( bd3D + ( tangent * sample2.x + bitangent * sample2.y ) * texelSize, dp ) ) +
				texture( shadowMap, vec4( bd3D + ( tangent * sample3.x + bitangent * sample3.y ) * texelSize, dp ) ) +
				texture( shadowMap, vec4( bd3D + ( tangent * sample4.x + bitangent * sample4.y ) * texelSize, dp ) )
			) * 0.2;
		}
		return mix( 1.0, shadow, shadowIntensity );
	}
	#elif defined( SHADOWMAP_TYPE_BASIC )
	float getPointShadow( samplerCube shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord, float shadowCameraNear, float shadowCameraFar ) {
		float shadow = 1.0;
		vec3 lightToPosition = shadowCoord.xyz;
		vec3 absVec = abs( lightToPosition );
		float viewSpaceZ = max( max( absVec.x, absVec.y ), absVec.z );
		if ( viewSpaceZ - shadowCameraFar <= 0.0 && viewSpaceZ - shadowCameraNear >= 0.0 ) {
			float dp = ( shadowCameraFar * ( viewSpaceZ - shadowCameraNear ) ) / ( viewSpaceZ * ( shadowCameraFar - shadowCameraNear ) );
			dp += shadowBias;
			vec3 bd3D = normalize( lightToPosition );
			float depth = textureCube( shadowMap, bd3D ).r;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				depth = 1.0 - depth;
			#endif
			shadow = step( dp, depth );
		}
		return mix( 1.0, shadow, shadowIntensity );
	}
	#endif
	#endif
#endif`,rm=`#if NUM_SPOT_LIGHT_COORDS > 0
	uniform mat4 spotLightMatrix[ NUM_SPOT_LIGHT_COORDS ];
	varying vec4 vSpotLightCoord[ NUM_SPOT_LIGHT_COORDS ];
#endif
#ifdef USE_SHADOWMAP
	#if NUM_DIR_LIGHT_SHADOWS > 0
		uniform mat4 directionalShadowMatrix[ NUM_DIR_LIGHT_SHADOWS ];
		varying vec4 vDirectionalShadowCoord[ NUM_DIR_LIGHT_SHADOWS ];
		struct DirectionalLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform DirectionalLightShadow directionalLightShadows[ NUM_DIR_LIGHT_SHADOWS ];
	#endif
	#if NUM_SPOT_LIGHT_SHADOWS > 0
		struct SpotLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform SpotLightShadow spotLightShadows[ NUM_SPOT_LIGHT_SHADOWS ];
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
		uniform mat4 pointShadowMatrix[ NUM_POINT_LIGHT_SHADOWS ];
		varying vec4 vPointShadowCoord[ NUM_POINT_LIGHT_SHADOWS ];
		struct PointLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
			float shadowCameraNear;
			float shadowCameraFar;
		};
		uniform PointLightShadow pointLightShadows[ NUM_POINT_LIGHT_SHADOWS ];
	#endif
#endif`,am=`#if ( defined( USE_SHADOWMAP ) && ( NUM_DIR_LIGHT_SHADOWS > 0 || NUM_POINT_LIGHT_SHADOWS > 0 ) ) || ( NUM_SPOT_LIGHT_COORDS > 0 )
	#ifdef HAS_NORMAL
		vec3 shadowWorldNormal = transformNormalByInverseViewMatrix( transformedNormal, viewMatrix );
	#else
		vec3 shadowWorldNormal = vec3( 0.0 );
	#endif
	vec4 shadowWorldPosition;
#endif
#if defined( USE_SHADOWMAP )
	#if NUM_DIR_LIGHT_SHADOWS > 0
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_DIR_LIGHT_SHADOWS; i ++ ) {
			shadowWorldPosition = worldPosition + vec4( shadowWorldNormal * directionalLightShadows[ i ].shadowNormalBias, 0 );
			vDirectionalShadowCoord[ i ] = directionalShadowMatrix[ i ] * shadowWorldPosition;
		}
		#pragma unroll_loop_end
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_POINT_LIGHT_SHADOWS; i ++ ) {
			shadowWorldPosition = worldPosition + vec4( shadowWorldNormal * pointLightShadows[ i ].shadowNormalBias, 0 );
			vPointShadowCoord[ i ] = pointShadowMatrix[ i ] * shadowWorldPosition;
		}
		#pragma unroll_loop_end
	#endif
#endif
#if NUM_SPOT_LIGHT_COORDS > 0
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SPOT_LIGHT_COORDS; i ++ ) {
		shadowWorldPosition = worldPosition;
		#if ( defined( USE_SHADOWMAP ) && UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS )
			shadowWorldPosition.xyz += shadowWorldNormal * spotLightShadows[ i ].shadowNormalBias;
		#endif
		vSpotLightCoord[ i ] = spotLightMatrix[ i ] * shadowWorldPosition;
	}
	#pragma unroll_loop_end
#endif`,om=`float getShadowMask() {
	float shadow = 1.0;
	#ifdef USE_SHADOWMAP
	#if NUM_DIR_LIGHT_SHADOWS > 0
	DirectionalLightShadow directionalLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_DIR_LIGHT_SHADOWS; i ++ ) {
		directionalLight = directionalLightShadows[ i ];
		shadow *= receiveShadow ? getShadow( directionalShadowMap[ i ], directionalLight.shadowMapSize, directionalLight.shadowIntensity, directionalLight.shadowBias, directionalLight.shadowRadius, vDirectionalShadowCoord[ i ] ) : 1.0;
	}
	#pragma unroll_loop_end
	#endif
	#if NUM_SPOT_LIGHT_SHADOWS > 0
	SpotLightShadow spotLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SPOT_LIGHT_SHADOWS; i ++ ) {
		spotLight = spotLightShadows[ i ];
		shadow *= receiveShadow ? getShadow( spotShadowMap[ i ], spotLight.shadowMapSize, spotLight.shadowIntensity, spotLight.shadowBias, spotLight.shadowRadius, vSpotLightCoord[ i ] ) : 1.0;
	}
	#pragma unroll_loop_end
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0 && ( defined( SHADOWMAP_TYPE_PCF ) || defined( SHADOWMAP_TYPE_BASIC ) )
	PointLightShadow pointLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_POINT_LIGHT_SHADOWS; i ++ ) {
		pointLight = pointLightShadows[ i ];
		shadow *= receiveShadow ? getPointShadow( pointShadowMap[ i ], pointLight.shadowMapSize, pointLight.shadowIntensity, pointLight.shadowBias, pointLight.shadowRadius, vPointShadowCoord[ i ], pointLight.shadowCameraNear, pointLight.shadowCameraFar ) : 1.0;
	}
	#pragma unroll_loop_end
	#endif
	#endif
	return shadow;
}`,lm=`#ifdef USE_SKINNING
	mat4 boneMatX = getBoneMatrix( skinIndex.x );
	mat4 boneMatY = getBoneMatrix( skinIndex.y );
	mat4 boneMatZ = getBoneMatrix( skinIndex.z );
	mat4 boneMatW = getBoneMatrix( skinIndex.w );
#endif`,hm=`#ifdef USE_SKINNING
	uniform mat4 bindMatrix;
	uniform mat4 bindMatrixInverse;
	uniform highp sampler2D boneTexture;
	mat4 getBoneMatrix( const in float i ) {
		int size = textureSize( boneTexture, 0 ).x;
		int j = int( i ) * 4;
		int x = j % size;
		int y = j / size;
		vec4 v1 = texelFetch( boneTexture, ivec2( x, y ), 0 );
		vec4 v2 = texelFetch( boneTexture, ivec2( x + 1, y ), 0 );
		vec4 v3 = texelFetch( boneTexture, ivec2( x + 2, y ), 0 );
		vec4 v4 = texelFetch( boneTexture, ivec2( x + 3, y ), 0 );
		return mat4( v1, v2, v3, v4 );
	}
#endif`,cm=`#ifdef USE_SKINNING
	vec4 skinVertex = bindMatrix * vec4( transformed, 1.0 );
	vec4 skinned = vec4( 0.0 );
	skinned += boneMatX * skinVertex * skinWeight.x;
	skinned += boneMatY * skinVertex * skinWeight.y;
	skinned += boneMatZ * skinVertex * skinWeight.z;
	skinned += boneMatW * skinVertex * skinWeight.w;
	transformed = ( bindMatrixInverse * skinned ).xyz;
#endif`,um=`#ifdef USE_SKINNING
	mat4 skinMatrix = mat4( 0.0 );
	skinMatrix += skinWeight.x * boneMatX;
	skinMatrix += skinWeight.y * boneMatY;
	skinMatrix += skinWeight.z * boneMatZ;
	skinMatrix += skinWeight.w * boneMatW;
	skinMatrix = bindMatrixInverse * skinMatrix * bindMatrix;
	objectNormal = vec4( skinMatrix * vec4( objectNormal, 0.0 ) ).xyz;
	#ifdef USE_TANGENT
		objectTangent = vec4( skinMatrix * vec4( objectTangent, 0.0 ) ).xyz;
	#endif
#endif`,dm=`float specularStrength;
#ifdef USE_SPECULARMAP
	vec4 texelSpecular = texture2D( specularMap, vSpecularMapUv );
	specularStrength = texelSpecular.r;
#else
	specularStrength = 1.0;
#endif`,fm=`#ifdef USE_SPECULARMAP
	uniform sampler2D specularMap;
#endif`,pm=`#if defined( TONE_MAPPING )
	gl_FragColor.rgb = toneMapping( gl_FragColor.rgb );
#endif`,mm=`#ifndef saturate
#define saturate( a ) clamp( a, 0.0, 1.0 )
#endif
uniform float toneMappingExposure;
vec3 LinearToneMapping( vec3 color ) {
	return saturate( toneMappingExposure * color );
}
vec3 ReinhardToneMapping( vec3 color ) {
	color *= toneMappingExposure;
	return saturate( color / ( vec3( 1.0 ) + color ) );
}
vec3 CineonToneMapping( vec3 color ) {
	color *= toneMappingExposure;
	color = max( vec3( 0.0 ), color - 0.004 );
	return pow( ( color * ( 6.2 * color + 0.5 ) ) / ( color * ( 6.2 * color + 1.7 ) + 0.06 ), vec3( 2.2 ) );
}
vec3 RRTAndODTFit( vec3 v ) {
	vec3 a = v * ( v + 0.0245786 ) - 0.000090537;
	vec3 b = v * ( 0.983729 * v + 0.4329510 ) + 0.238081;
	return a / b;
}
vec3 ACESFilmicToneMapping( vec3 color ) {
	const mat3 ACESInputMat = mat3(
		vec3( 0.59719, 0.07600, 0.02840 ),		vec3( 0.35458, 0.90834, 0.13383 ),
		vec3( 0.04823, 0.01566, 0.83777 )
	);
	const mat3 ACESOutputMat = mat3(
		vec3(  1.60475, -0.10208, -0.00327 ),		vec3( -0.53108,  1.10813, -0.07276 ),
		vec3( -0.07367, -0.00605,  1.07602 )
	);
	color *= toneMappingExposure / 0.6;
	color = ACESInputMat * color;
	color = RRTAndODTFit( color );
	color = ACESOutputMat * color;
	return saturate( color );
}
const mat3 LINEAR_REC2020_TO_LINEAR_SRGB = mat3(
	vec3( 1.6605, - 0.1246, - 0.0182 ),
	vec3( - 0.5876, 1.1329, - 0.1006 ),
	vec3( - 0.0728, - 0.0083, 1.1187 )
);
const mat3 LINEAR_SRGB_TO_LINEAR_REC2020 = mat3(
	vec3( 0.6274, 0.0691, 0.0164 ),
	vec3( 0.3293, 0.9195, 0.0880 ),
	vec3( 0.0433, 0.0113, 0.8956 )
);
vec3 agxDefaultContrastApprox( vec3 x ) {
	vec3 x2 = x * x;
	vec3 x4 = x2 * x2;
	return + 15.5 * x4 * x2
		- 40.14 * x4 * x
		+ 31.96 * x4
		- 6.868 * x2 * x
		+ 0.4298 * x2
		+ 0.1191 * x
		- 0.00232;
}
vec3 AgXToneMapping( vec3 color ) {
	const mat3 AgXInsetMatrix = mat3(
		vec3( 0.856627153315983, 0.137318972929847, 0.11189821299995 ),
		vec3( 0.0951212405381588, 0.761241990602591, 0.0767994186031903 ),
		vec3( 0.0482516061458583, 0.101439036467562, 0.811302368396859 )
	);
	const mat3 AgXOutsetMatrix = mat3(
		vec3( 1.1271005818144368, - 0.1413297634984383, - 0.14132976349843826 ),
		vec3( - 0.11060664309660323, 1.157823702216272, - 0.11060664309660294 ),
		vec3( - 0.016493938717834573, - 0.016493938717834257, 1.2519364065950405 )
	);
	const float AgxMinEv = - 12.47393;	const float AgxMaxEv = 4.026069;
	color *= toneMappingExposure;
	color = LINEAR_SRGB_TO_LINEAR_REC2020 * color;
	color = AgXInsetMatrix * color;
	color = max( color, 1e-10 );	color = log2( color );
	color = ( color - AgxMinEv ) / ( AgxMaxEv - AgxMinEv );
	color = clamp( color, 0.0, 1.0 );
	color = agxDefaultContrastApprox( color );
	color = AgXOutsetMatrix * color;
	color = pow( max( vec3( 0.0 ), color ), vec3( 2.2 ) );
	color = LINEAR_REC2020_TO_LINEAR_SRGB * color;
	color = clamp( color, 0.0, 1.0 );
	return color;
}
vec3 NeutralToneMapping( vec3 color ) {
	const float StartCompression = 0.8 - 0.04;
	const float Desaturation = 0.15;
	color *= toneMappingExposure;
	float x = min( color.r, min( color.g, color.b ) );
	float offset = x < 0.08 ? x - 6.25 * x * x : 0.04;
	color -= offset;
	float peak = max( color.r, max( color.g, color.b ) );
	if ( peak < StartCompression ) return color;
	float d = 1. - StartCompression;
	float newPeak = 1. - d * d / ( peak + d - StartCompression );
	color *= newPeak / peak;
	float g = 1. - 1. / ( Desaturation * ( peak - newPeak ) + 1. );
	return mix( color, vec3( newPeak ), g );
}
vec3 CustomToneMapping( vec3 color ) { return color; }`,gm=`#ifdef USE_TRANSMISSION
	material.transmission = transmission;
	material.transmissionAlpha = 1.0;
	material.thickness = thickness;
	material.attenuationDistance = attenuationDistance;
	material.attenuationColor = attenuationColor;
	#ifdef USE_TRANSMISSIONMAP
		material.transmission *= texture2D( transmissionMap, vTransmissionMapUv ).r;
	#endif
	#ifdef USE_THICKNESSMAP
		material.thickness *= texture2D( thicknessMap, vThicknessMapUv ).g;
	#endif
	vec3 pos = vWorldPosition;
	vec3 v = normalize( cameraPosition - pos );
	vec3 n = transformNormalByInverseViewMatrix( normal, viewMatrix );
	vec4 transmitted = getIBLVolumeRefraction(
		n, v, material.roughness, material.diffuseContribution, material.specularColorBlended, material.specularF90,
		pos, modelMatrix, viewMatrix, projectionMatrix, material.dispersion, material.ior, material.thickness,
		material.attenuationColor, material.attenuationDistance );
	material.transmissionAlpha = mix( material.transmissionAlpha, transmitted.a, material.transmission );
	totalDiffuse = mix( totalDiffuse, transmitted.rgb, material.transmission );
#endif`,xm=`#ifdef USE_TRANSMISSION
	uniform float transmission;
	uniform float thickness;
	uniform float attenuationDistance;
	uniform vec3 attenuationColor;
	#ifdef USE_TRANSMISSIONMAP
		uniform sampler2D transmissionMap;
	#endif
	#ifdef USE_THICKNESSMAP
		uniform sampler2D thicknessMap;
	#endif
	uniform vec2 transmissionSamplerSize;
	uniform sampler2D transmissionSamplerMap;
	uniform mat4 modelMatrix;
	uniform mat4 projectionMatrix;
	varying vec3 vWorldPosition;
	float w0( float a ) {
		return ( 1.0 / 6.0 ) * ( a * ( a * ( - a + 3.0 ) - 3.0 ) + 1.0 );
	}
	float w1( float a ) {
		return ( 1.0 / 6.0 ) * ( a *  a * ( 3.0 * a - 6.0 ) + 4.0 );
	}
	float w2( float a ){
		return ( 1.0 / 6.0 ) * ( a * ( a * ( - 3.0 * a + 3.0 ) + 3.0 ) + 1.0 );
	}
	float w3( float a ) {
		return ( 1.0 / 6.0 ) * ( a * a * a );
	}
	float g0( float a ) {
		return w0( a ) + w1( a );
	}
	float g1( float a ) {
		return w2( a ) + w3( a );
	}
	float h0( float a ) {
		return - 1.0 + w1( a ) / ( w0( a ) + w1( a ) );
	}
	float h1( float a ) {
		return 1.0 + w3( a ) / ( w2( a ) + w3( a ) );
	}
	vec4 bicubic( sampler2D tex, vec2 uv, vec4 texelSize, float lod ) {
		uv = uv * texelSize.zw + 0.5;
		vec2 iuv = floor( uv );
		vec2 fuv = fract( uv );
		float g0x = g0( fuv.x );
		float g1x = g1( fuv.x );
		float h0x = h0( fuv.x );
		float h1x = h1( fuv.x );
		float h0y = h0( fuv.y );
		float h1y = h1( fuv.y );
		vec2 p0 = ( vec2( iuv.x + h0x, iuv.y + h0y ) - 0.5 ) * texelSize.xy;
		vec2 p1 = ( vec2( iuv.x + h1x, iuv.y + h0y ) - 0.5 ) * texelSize.xy;
		vec2 p2 = ( vec2( iuv.x + h0x, iuv.y + h1y ) - 0.5 ) * texelSize.xy;
		vec2 p3 = ( vec2( iuv.x + h1x, iuv.y + h1y ) - 0.5 ) * texelSize.xy;
		return g0( fuv.y ) * ( g0x * textureLod( tex, p0, lod ) + g1x * textureLod( tex, p1, lod ) ) +
			g1( fuv.y ) * ( g0x * textureLod( tex, p2, lod ) + g1x * textureLod( tex, p3, lod ) );
	}
	vec4 textureBicubic( sampler2D sampler, vec2 uv, float lod ) {
		vec2 fLodSize = vec2( textureSize( sampler, int( lod ) ) );
		vec2 cLodSize = vec2( textureSize( sampler, int( lod + 1.0 ) ) );
		vec2 fLodSizeInv = 1.0 / fLodSize;
		vec2 cLodSizeInv = 1.0 / cLodSize;
		vec4 fSample = bicubic( sampler, uv, vec4( fLodSizeInv, fLodSize ), floor( lod ) );
		vec4 cSample = bicubic( sampler, uv, vec4( cLodSizeInv, cLodSize ), ceil( lod ) );
		return mix( fSample, cSample, fract( lod ) );
	}
	vec3 getVolumeTransmissionRay( const in vec3 n, const in vec3 v, const in float thickness, const in float ior, const in mat4 modelMatrix ) {
		vec3 refractionVector = refract( - v, normalize( n ), 1.0 / ior );
		vec3 modelScale;
		modelScale.x = length( vec3( modelMatrix[ 0 ].xyz ) );
		modelScale.y = length( vec3( modelMatrix[ 1 ].xyz ) );
		modelScale.z = length( vec3( modelMatrix[ 2 ].xyz ) );
		return normalize( refractionVector ) * thickness * modelScale;
	}
	float applyIorToRoughness( const in float roughness, const in float ior ) {
		return roughness * clamp( ior * 2.0 - 2.0, 0.0, 1.0 );
	}
	vec4 getTransmissionSample( const in vec2 fragCoord, const in float roughness, const in float ior ) {
		float lod = log2( transmissionSamplerSize.x ) * applyIorToRoughness( roughness, ior );
		return textureBicubic( transmissionSamplerMap, fragCoord.xy, lod );
	}
	vec3 volumeAttenuation( const in float transmissionDistance, const in vec3 attenuationColor, const in float attenuationDistance ) {
		if ( isinf( attenuationDistance ) ) {
			return vec3( 1.0 );
		} else {
			vec3 attenuationCoefficient = -log( attenuationColor ) / attenuationDistance;
			vec3 transmittance = exp( - attenuationCoefficient * transmissionDistance );			return transmittance;
		}
	}
	vec4 getIBLVolumeRefraction( const in vec3 n, const in vec3 v, const in float roughness, const in vec3 diffuseColor,
		const in vec3 specularColor, const in float specularF90, const in vec3 position, const in mat4 modelMatrix,
		const in mat4 viewMatrix, const in mat4 projMatrix, const in float dispersion, const in float ior, const in float thickness,
		const in vec3 attenuationColor, const in float attenuationDistance ) {
		vec4 transmittedLight;
		vec3 transmittance;
		#ifdef USE_DISPERSION
			float halfSpread = ( ior - 1.0 ) * 0.025 * dispersion;
			vec3 iors = vec3( ior - halfSpread, ior, ior + halfSpread );
			for ( int i = 0; i < 3; i ++ ) {
				vec3 transmissionRay = getVolumeTransmissionRay( n, v, thickness, iors[ i ], modelMatrix );
				vec3 refractedRayExit = position + transmissionRay;
				vec4 ndcPos = projMatrix * viewMatrix * vec4( refractedRayExit, 1.0 );
				vec2 refractionCoords = ndcPos.xy / ndcPos.w;
				refractionCoords += 1.0;
				refractionCoords /= 2.0;
				vec4 transmissionSample = getTransmissionSample( refractionCoords, roughness, iors[ i ] );
				transmittedLight[ i ] = transmissionSample[ i ];
				transmittedLight.a += transmissionSample.a;
				transmittance[ i ] = diffuseColor[ i ] * volumeAttenuation( length( transmissionRay ), attenuationColor, attenuationDistance )[ i ];
			}
			transmittedLight.a /= 3.0;
		#else
			vec3 transmissionRay = getVolumeTransmissionRay( n, v, thickness, ior, modelMatrix );
			vec3 refractedRayExit = position + transmissionRay;
			vec4 ndcPos = projMatrix * viewMatrix * vec4( refractedRayExit, 1.0 );
			vec2 refractionCoords = ndcPos.xy / ndcPos.w;
			refractionCoords += 1.0;
			refractionCoords /= 2.0;
			transmittedLight = getTransmissionSample( refractionCoords, roughness, ior );
			transmittance = diffuseColor * volumeAttenuation( length( transmissionRay ), attenuationColor, attenuationDistance );
		#endif
		vec3 attenuatedColor = transmittance * transmittedLight.rgb;
		vec3 F = EnvironmentBRDF( n, v, specularColor, specularF90, roughness );
		float transmittanceFactor = ( transmittance.r + transmittance.g + transmittance.b ) / 3.0;
		return vec4( ( 1.0 - F ) * attenuatedColor, 1.0 - ( 1.0 - transmittedLight.a ) * transmittanceFactor );
	}
#endif`,_m=`#if defined( USE_UV ) || defined( USE_ANISOTROPY )
	varying vec2 vUv;
#endif
#ifdef USE_MAP
	varying vec2 vMapUv;
#endif
#ifdef USE_ALPHAMAP
	varying vec2 vAlphaMapUv;
#endif
#ifdef USE_LIGHTMAP
	varying vec2 vLightMapUv;
#endif
#ifdef USE_AOMAP
	varying vec2 vAoMapUv;
#endif
#ifdef USE_BUMPMAP
	varying vec2 vBumpMapUv;
#endif
#ifdef USE_NORMALMAP
	varying vec2 vNormalMapUv;
#endif
#ifdef USE_EMISSIVEMAP
	varying vec2 vEmissiveMapUv;
#endif
#ifdef USE_METALNESSMAP
	varying vec2 vMetalnessMapUv;
#endif
#ifdef USE_ROUGHNESSMAP
	varying vec2 vRoughnessMapUv;
#endif
#ifdef USE_ANISOTROPYMAP
	varying vec2 vAnisotropyMapUv;
#endif
#ifdef USE_CLEARCOATMAP
	varying vec2 vClearcoatMapUv;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	varying vec2 vClearcoatNormalMapUv;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	varying vec2 vClearcoatRoughnessMapUv;
#endif
#ifdef USE_IRIDESCENCEMAP
	varying vec2 vIridescenceMapUv;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	varying vec2 vIridescenceThicknessMapUv;
#endif
#ifdef USE_SHEEN_COLORMAP
	varying vec2 vSheenColorMapUv;
#endif
#ifdef USE_SHEEN_ROUGHNESSMAP
	varying vec2 vSheenRoughnessMapUv;
#endif
#ifdef USE_SPECULARMAP
	varying vec2 vSpecularMapUv;
#endif
#ifdef USE_SPECULAR_COLORMAP
	varying vec2 vSpecularColorMapUv;
#endif
#ifdef USE_SPECULAR_INTENSITYMAP
	varying vec2 vSpecularIntensityMapUv;
#endif
#ifdef USE_TRANSMISSIONMAP
	uniform mat3 transmissionMapTransform;
	varying vec2 vTransmissionMapUv;
#endif
#ifdef USE_THICKNESSMAP
	uniform mat3 thicknessMapTransform;
	varying vec2 vThicknessMapUv;
#endif`,ym=`#if defined( USE_UV ) || defined( USE_ANISOTROPY )
	varying vec2 vUv;
#endif
#ifdef USE_MAP
	uniform mat3 mapTransform;
	varying vec2 vMapUv;
#endif
#ifdef USE_ALPHAMAP
	uniform mat3 alphaMapTransform;
	varying vec2 vAlphaMapUv;
#endif
#ifdef USE_LIGHTMAP
	uniform mat3 lightMapTransform;
	varying vec2 vLightMapUv;
#endif
#ifdef USE_AOMAP
	uniform mat3 aoMapTransform;
	varying vec2 vAoMapUv;
#endif
#ifdef USE_BUMPMAP
	uniform mat3 bumpMapTransform;
	varying vec2 vBumpMapUv;
#endif
#ifdef USE_NORMALMAP
	uniform mat3 normalMapTransform;
	varying vec2 vNormalMapUv;
#endif
#ifdef USE_DISPLACEMENTMAP
	uniform mat3 displacementMapTransform;
	varying vec2 vDisplacementMapUv;
#endif
#ifdef USE_EMISSIVEMAP
	uniform mat3 emissiveMapTransform;
	varying vec2 vEmissiveMapUv;
#endif
#ifdef USE_METALNESSMAP
	uniform mat3 metalnessMapTransform;
	varying vec2 vMetalnessMapUv;
#endif
#ifdef USE_ROUGHNESSMAP
	uniform mat3 roughnessMapTransform;
	varying vec2 vRoughnessMapUv;
#endif
#ifdef USE_ANISOTROPYMAP
	uniform mat3 anisotropyMapTransform;
	varying vec2 vAnisotropyMapUv;
#endif
#ifdef USE_CLEARCOATMAP
	uniform mat3 clearcoatMapTransform;
	varying vec2 vClearcoatMapUv;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	uniform mat3 clearcoatNormalMapTransform;
	varying vec2 vClearcoatNormalMapUv;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	uniform mat3 clearcoatRoughnessMapTransform;
	varying vec2 vClearcoatRoughnessMapUv;
#endif
#ifdef USE_SHEEN_COLORMAP
	uniform mat3 sheenColorMapTransform;
	varying vec2 vSheenColorMapUv;
#endif
#ifdef USE_SHEEN_ROUGHNESSMAP
	uniform mat3 sheenRoughnessMapTransform;
	varying vec2 vSheenRoughnessMapUv;
#endif
#ifdef USE_IRIDESCENCEMAP
	uniform mat3 iridescenceMapTransform;
	varying vec2 vIridescenceMapUv;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	uniform mat3 iridescenceThicknessMapTransform;
	varying vec2 vIridescenceThicknessMapUv;
#endif
#ifdef USE_SPECULARMAP
	uniform mat3 specularMapTransform;
	varying vec2 vSpecularMapUv;
#endif
#ifdef USE_SPECULAR_COLORMAP
	uniform mat3 specularColorMapTransform;
	varying vec2 vSpecularColorMapUv;
#endif
#ifdef USE_SPECULAR_INTENSITYMAP
	uniform mat3 specularIntensityMapTransform;
	varying vec2 vSpecularIntensityMapUv;
#endif
#ifdef USE_TRANSMISSIONMAP
	uniform mat3 transmissionMapTransform;
	varying vec2 vTransmissionMapUv;
#endif
#ifdef USE_THICKNESSMAP
	uniform mat3 thicknessMapTransform;
	varying vec2 vThicknessMapUv;
#endif`,vm=`#if defined( USE_UV ) || defined( USE_ANISOTROPY )
	vUv = vec3( uv, 1 ).xy;
#endif
#ifdef USE_MAP
	vMapUv = ( mapTransform * vec3( MAP_UV, 1 ) ).xy;
#endif
#ifdef USE_ALPHAMAP
	vAlphaMapUv = ( alphaMapTransform * vec3( ALPHAMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_LIGHTMAP
	vLightMapUv = ( lightMapTransform * vec3( LIGHTMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_AOMAP
	vAoMapUv = ( aoMapTransform * vec3( AOMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_BUMPMAP
	vBumpMapUv = ( bumpMapTransform * vec3( BUMPMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_NORMALMAP
	vNormalMapUv = ( normalMapTransform * vec3( NORMALMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_DISPLACEMENTMAP
	vDisplacementMapUv = ( displacementMapTransform * vec3( DISPLACEMENTMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_EMISSIVEMAP
	vEmissiveMapUv = ( emissiveMapTransform * vec3( EMISSIVEMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_METALNESSMAP
	vMetalnessMapUv = ( metalnessMapTransform * vec3( METALNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_ROUGHNESSMAP
	vRoughnessMapUv = ( roughnessMapTransform * vec3( ROUGHNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_ANISOTROPYMAP
	vAnisotropyMapUv = ( anisotropyMapTransform * vec3( ANISOTROPYMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_CLEARCOATMAP
	vClearcoatMapUv = ( clearcoatMapTransform * vec3( CLEARCOATMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	vClearcoatNormalMapUv = ( clearcoatNormalMapTransform * vec3( CLEARCOAT_NORMALMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	vClearcoatRoughnessMapUv = ( clearcoatRoughnessMapTransform * vec3( CLEARCOAT_ROUGHNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_IRIDESCENCEMAP
	vIridescenceMapUv = ( iridescenceMapTransform * vec3( IRIDESCENCEMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	vIridescenceThicknessMapUv = ( iridescenceThicknessMapTransform * vec3( IRIDESCENCE_THICKNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SHEEN_COLORMAP
	vSheenColorMapUv = ( sheenColorMapTransform * vec3( SHEEN_COLORMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SHEEN_ROUGHNESSMAP
	vSheenRoughnessMapUv = ( sheenRoughnessMapTransform * vec3( SHEEN_ROUGHNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SPECULARMAP
	vSpecularMapUv = ( specularMapTransform * vec3( SPECULARMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SPECULAR_COLORMAP
	vSpecularColorMapUv = ( specularColorMapTransform * vec3( SPECULAR_COLORMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SPECULAR_INTENSITYMAP
	vSpecularIntensityMapUv = ( specularIntensityMapTransform * vec3( SPECULAR_INTENSITYMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_TRANSMISSIONMAP
	vTransmissionMapUv = ( transmissionMapTransform * vec3( TRANSMISSIONMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_THICKNESSMAP
	vThicknessMapUv = ( thicknessMapTransform * vec3( THICKNESSMAP_UV, 1 ) ).xy;
#endif`,bm=`#if defined( USE_ENVMAP ) || defined( DISTANCE ) || defined ( USE_SHADOWMAP ) || defined ( USE_TRANSMISSION ) || NUM_SPOT_LIGHT_COORDS > 0
	vec4 worldPosition = vec4( transformed, 1.0 );
	#ifdef USE_BATCHING
		worldPosition = batchingMatrix * worldPosition;
	#endif
	#ifdef USE_INSTANCING
		worldPosition = instanceMatrix * worldPosition;
	#endif
	worldPosition = modelMatrix * worldPosition;
#endif`,Sm=`varying vec2 vUv;
uniform mat3 uvTransform;
void main() {
	vUv = ( uvTransform * vec3( uv, 1 ) ).xy;
	gl_Position = vec4( position.xy, 1.0, 1.0 );
}`,Mm=`uniform sampler2D t2D;
uniform float backgroundIntensity;
varying vec2 vUv;
void main() {
	vec4 texColor = texture2D( t2D, vUv );
	#ifdef DECODE_VIDEO_TEXTURE
		texColor = vec4( mix( pow( texColor.rgb * 0.9478672986 + vec3( 0.0521327014 ), vec3( 2.4 ) ), texColor.rgb * 0.0773993808, vec3( lessThanEqual( texColor.rgb, vec3( 0.04045 ) ) ) ), texColor.w );
	#endif
	texColor.rgb *= backgroundIntensity;
	gl_FragColor = texColor;
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,wm=`varying vec3 vWorldDirection;
#include <common>
void main() {
	vWorldDirection = transformDirection( position, modelMatrix );
	#include <begin_vertex>
	#include <project_vertex>
	gl_Position.z = gl_Position.w;
}`,Em=`#ifdef ENVMAP_TYPE_CUBE
	uniform samplerCube envMap;
#elif defined( ENVMAP_TYPE_CUBE_UV )
	uniform sampler2D envMap;
#endif
uniform float backgroundBlurriness;
uniform float backgroundIntensity;
uniform mat3 backgroundRotation;
varying vec3 vWorldDirection;
#include <cube_uv_reflection_fragment>
void main() {
	#ifdef ENVMAP_TYPE_CUBE
		vec4 texColor = textureCube( envMap, backgroundRotation * vWorldDirection );
	#elif defined( ENVMAP_TYPE_CUBE_UV )
		vec4 texColor = textureCubeUV( envMap, backgroundRotation * vWorldDirection, backgroundBlurriness );
	#else
		vec4 texColor = vec4( 0.0, 0.0, 0.0, 1.0 );
	#endif
	texColor.rgb *= backgroundIntensity;
	gl_FragColor = texColor;
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,Tm=`varying vec3 vWorldDirection;
#include <common>
void main() {
	vWorldDirection = transformDirection( position, modelMatrix );
	#include <begin_vertex>
	#include <project_vertex>
	gl_Position.z = gl_Position.w;
}`,Am=`uniform samplerCube tCube;
uniform float tFlip;
uniform float opacity;
varying vec3 vWorldDirection;
void main() {
	vec4 texColor = textureCube( tCube, vec3( tFlip * vWorldDirection.x, vWorldDirection.yz ) );
	gl_FragColor = texColor;
	gl_FragColor.a *= opacity;
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,Rm=`#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
varying vec2 vHighPrecisionZW;
void main() {
	#include <uv_vertex>
	#include <batching_vertex>
	#include <skinbase_vertex>
	#include <morphinstance_vertex>
	#ifdef USE_DISPLACEMENTMAP
		#include <beginnormal_vertex>
		#include <morphnormal_vertex>
		#include <skinnormal_vertex>
	#endif
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vHighPrecisionZW = gl_Position.zw;
}`,Cm=`#if DEPTH_PACKING == 3200
	uniform float opacity;
#endif
#include <common>
#include <packing>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
varying vec2 vHighPrecisionZW;
void main() {
	vec4 diffuseColor = vec4( 1.0 );
	#include <clipping_planes_fragment>
	#if DEPTH_PACKING == 3200
		diffuseColor.a = opacity;
	#endif
	#include <map_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <logdepthbuf_fragment>
	#ifdef USE_REVERSED_DEPTH_BUFFER
		float fragCoordZ = vHighPrecisionZW[ 0 ] / vHighPrecisionZW[ 1 ];
	#else
		float fragCoordZ = 0.5 * vHighPrecisionZW[ 0 ] / vHighPrecisionZW[ 1 ] + 0.5;
	#endif
	#if DEPTH_PACKING == 3200
		gl_FragColor = vec4( vec3( 1.0 - fragCoordZ ), opacity );
	#elif DEPTH_PACKING == 3201
		gl_FragColor = packDepthToRGBA( fragCoordZ );
	#elif DEPTH_PACKING == 3202
		gl_FragColor = vec4( packDepthToRGB( fragCoordZ ), 1.0 );
	#elif DEPTH_PACKING == 3203
		gl_FragColor = vec4( packDepthToRG( fragCoordZ ), 0.0, 1.0 );
	#endif
}`,Pm=`#define DISTANCE
varying vec3 vWorldPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <batching_vertex>
	#include <skinbase_vertex>
	#include <morphinstance_vertex>
	#ifdef USE_DISPLACEMENTMAP
		#include <beginnormal_vertex>
		#include <morphnormal_vertex>
		#include <skinnormal_vertex>
	#endif
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <worldpos_vertex>
	#include <clipping_planes_vertex>
	vWorldPosition = worldPosition.xyz;
}`;var Im=`#define DISTANCE
uniform vec3 referencePosition;
uniform float nearDistance;
uniform float farDistance;
varying vec3 vWorldPosition;
#include <common>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( 1.0 );
	#include <clipping_planes_fragment>
	#include <map_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	float dist = length( vWorldPosition - referencePosition );
	dist = ( dist - nearDistance ) / ( farDistance - nearDistance );
	dist = saturate( dist );
	gl_FragColor = vec4( dist, 0.0, 0.0, 1.0 );
}`,Lm=`varying vec3 vWorldDirection;
#include <common>
void main() {
	vWorldDirection = transformDirection( position, modelMatrix );
	#include <begin_vertex>
	#include <project_vertex>
}`,Nm=`uniform sampler2D tEquirect;
varying vec3 vWorldDirection;
#include <common>
void main() {
	vec3 direction = normalize( vWorldDirection );
	vec2 sampleUV = equirectUv( direction );
	gl_FragColor = texture2D( tEquirect, sampleUV );
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,Dm=`uniform float scale;
attribute float lineDistance;
varying float vLineDistance;
#include <common>
#include <uv_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	vLineDistance = scale * lineDistance;
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <fog_vertex>
}`,Um=`uniform vec3 diffuse;
uniform float opacity;
uniform float dashSize;
uniform float totalSize;
varying float vLineDistance;
#include <common>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <fog_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	if ( mod( vLineDistance, totalSize ) > dashSize ) {
		discard;
	}
	vec3 outgoingLight = vec3( 0.0 );
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	outgoingLight = diffuseColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
}`,Fm=`#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <envmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#if defined ( USE_ENVMAP ) || defined ( USE_SKINNING )
		#include <beginnormal_vertex>
		#include <morphnormal_vertex>
		#include <skinbase_vertex>
		#include <skinnormal_vertex>
		#include <defaultnormal_vertex>
	#endif
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <worldpos_vertex>
	#include <envmap_vertex>
	#include <fog_vertex>
}`,Om=`uniform vec3 diffuse;
uniform float opacity;
#ifndef FLAT_SHADED
	varying vec3 vNormal;
#endif
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_pars_fragment>
#include <fog_pars_fragment>
#include <specularmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <specularmap_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	#ifdef USE_LIGHTMAP
		vec4 lightMapTexel = texture2D( lightMap, vLightMapUv );
		reflectedLight.indirectDiffuse += lightMapTexel.rgb * lightMapIntensity * RECIPROCAL_PI;
	#else
		reflectedLight.indirectDiffuse += vec3( 1.0 );
	#endif
	#include <aomap_fragment>
	reflectedLight.indirectDiffuse *= diffuseColor.rgb;
	vec3 outgoingLight = reflectedLight.indirectDiffuse;
	#include <envmap_fragment>
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,Bm=`#define LAMBERT
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <envmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <envmap_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,zm=`#define LAMBERT
uniform vec3 diffuse;
uniform vec3 emissive;
uniform float opacity;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <cube_uv_reflection_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_pars_fragment>
#include <envmap_physical_pars_fragment>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_lambert_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <specularmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <specularmap_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_lambert_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 outgoingLight = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse + totalEmissiveRadiance;
	#include <envmap_fragment>
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,km=`#define MATCAP
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <color_pars_vertex>
#include <displacementmap_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <fog_vertex>
	vViewPosition = - mvPosition.xyz;
}`,Gm=`#define MATCAP
uniform vec3 diffuse;
uniform float opacity;
uniform sampler2D matcap;
varying vec3 vViewPosition;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <fog_pars_fragment>
#include <normal_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	vec3 viewDir = normalize( vViewPosition );
	vec3 x = normalize( vec3( viewDir.z, 0.0, - viewDir.x ) );
	vec3 y = cross( viewDir, x );
	vec2 uv = vec2( dot( x, normal ), dot( y, normal ) ) * 0.495 + 0.5;
	#ifdef USE_MATCAP
		vec4 matcapColor = texture2D( matcap, uv );
	#else
		vec4 matcapColor = vec4( vec3( mix( 0.2, 0.8, uv.y ) ), 1.0 );
	#endif
	vec3 outgoingLight = diffuseColor.rgb * matcapColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,Hm=`#define NORMAL
#if defined( FLAT_SHADED ) || defined( USE_BUMPMAP ) || defined( USE_NORMALMAP_TANGENTSPACE )
	varying vec3 vViewPosition;
#endif
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphinstance_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
#if defined( FLAT_SHADED ) || defined( USE_BUMPMAP ) || defined( USE_NORMALMAP_TANGENTSPACE )
	vViewPosition = - mvPosition.xyz;
#endif
}`,Vm=`#define NORMAL
uniform float opacity;
#if defined( FLAT_SHADED ) || defined( USE_BUMPMAP ) || defined( USE_NORMALMAP_TANGENTSPACE )
	varying vec3 vViewPosition;
#endif
#include <uv_pars_fragment>
#include <normal_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( 0.0, 0.0, 0.0, opacity );
	#include <clipping_planes_fragment>
	#include <logdepthbuf_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	gl_FragColor = vec4( normalize( normal ) * 0.5 + 0.5, diffuseColor.a );
	#ifdef OPAQUE
		gl_FragColor.a = 1.0;
	#endif
}`,Wm=`#define PHONG
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <envmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphinstance_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <envmap_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,Xm=`#define PHONG
uniform vec3 diffuse;
uniform vec3 emissive;
uniform vec3 specular;
uniform float shininess;
uniform float opacity;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <cube_uv_reflection_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_pars_fragment>
#include <envmap_physical_pars_fragment>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_phong_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <specularmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <specularmap_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_phong_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 outgoingLight = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse + reflectedLight.directSpecular + reflectedLight.indirectSpecular + totalEmissiveRadiance;
	#include <envmap_fragment>
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,qm=`#define STANDARD
varying vec3 vViewPosition;
#ifdef USE_TRANSMISSION
	varying vec3 vWorldPosition;
#endif
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
#ifdef USE_TRANSMISSION
	vWorldPosition = worldPosition.xyz;
#endif
}`,Ym=`#define STANDARD
#ifdef PHYSICAL
	#define IOR
	#define USE_SPECULAR
#endif
uniform vec3 diffuse;
uniform vec3 emissive;
uniform float roughness;
uniform float metalness;
uniform float opacity;
#ifdef IOR
	uniform float ior;
#endif
#ifdef USE_SPECULAR
	uniform float specularIntensity;
	uniform vec3 specularColor;
	#ifdef USE_SPECULAR_COLORMAP
		uniform sampler2D specularColorMap;
	#endif
	#ifdef USE_SPECULAR_INTENSITYMAP
		uniform sampler2D specularIntensityMap;
	#endif
#endif
#ifdef USE_CLEARCOAT
	uniform float clearcoat;
	uniform float clearcoatRoughness;
#endif
#ifdef USE_DISPERSION
	uniform float dispersion;
#endif
#ifdef USE_IRIDESCENCE
	uniform float iridescence;
	uniform float iridescenceIOR;
	uniform float iridescenceThicknessMinimum;
	uniform float iridescenceThicknessMaximum;
#endif
#ifdef USE_SHEEN
	uniform vec3 sheenColor;
	uniform float sheenRoughness;
	#ifdef USE_SHEEN_COLORMAP
		uniform sampler2D sheenColorMap;
	#endif
	#ifdef USE_SHEEN_ROUGHNESSMAP
		uniform sampler2D sheenRoughnessMap;
	#endif
#endif
#ifdef USE_ANISOTROPY
	uniform vec2 anisotropyVector;
	#ifdef USE_ANISOTROPYMAP
		uniform sampler2D anisotropyMap;
	#endif
#endif
varying vec3 vViewPosition;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <iridescence_fragment>
#include <cube_uv_reflection_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_physical_pars_fragment>
#include <fog_pars_fragment>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_physical_pars_fragment>
#include <transmission_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <clearcoat_pars_fragment>
#include <iridescence_pars_fragment>
#include <roughnessmap_pars_fragment>
#include <metalnessmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <roughnessmap_fragment>
	#include <metalnessmap_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <clearcoat_normal_fragment_begin>
	#include <clearcoat_normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_physical_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 totalDiffuse = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse;
	vec3 totalSpecular = reflectedLight.directSpecular + reflectedLight.indirectSpecular;
	#include <transmission_fragment>
	vec3 outgoingLight = totalDiffuse + totalSpecular + totalEmissiveRadiance;
	#ifdef USE_SHEEN
 
		outgoingLight = outgoingLight + sheenSpecularDirect + sheenSpecularIndirect;
 
 	#endif
	#ifdef USE_CLEARCOAT
		float dotNVcc = saturate( dot( geometryClearcoatNormal, geometryViewDir ) );
		vec3 Fcc = F_Schlick( material.clearcoatF0, material.clearcoatF90, dotNVcc );
		outgoingLight = outgoingLight * ( 1.0 - material.clearcoat * Fcc ) + ( clearcoatSpecularDirect + clearcoatSpecularIndirect ) * material.clearcoat;
	#endif
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,Zm=`#define TOON
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,$m=`#define TOON
uniform vec3 diffuse;
uniform vec3 emissive;
uniform float opacity;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <gradientmap_pars_fragment>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_toon_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_toon_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 outgoingLight = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse + totalEmissiveRadiance;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,Jm=`uniform float size;
uniform float scale;
#include <common>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
#ifdef USE_POINTS_UV
	varying vec2 vUv;
	uniform mat3 uvTransform;
#endif
void main() {
	#ifdef USE_POINTS_UV
		vUv = ( uvTransform * vec3( uv, 1 ) ).xy;
	#endif
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <project_vertex>
	gl_PointSize = size;
	#ifdef USE_SIZEATTENUATION
		bool isPerspective = isPerspectiveMatrix( projectionMatrix );
		if ( isPerspective ) gl_PointSize *= ( scale / - mvPosition.z );
	#endif
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <worldpos_vertex>
	#include <fog_vertex>
}`,Km=`uniform vec3 diffuse;
uniform float opacity;
#include <common>
#include <color_pars_fragment>
#include <map_particle_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <fog_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	vec3 outgoingLight = vec3( 0.0 );
	#include <logdepthbuf_fragment>
	#include <map_particle_fragment>
	#include <color_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	outgoingLight = diffuseColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
}`,jm=`#include <common>
#include <batching_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <shadowmap_pars_vertex>
void main() {
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphinstance_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <worldpos_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,Qm=`uniform vec3 color;
uniform float opacity;
#include <common>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <logdepthbuf_pars_fragment>
#include <shadowmap_pars_fragment>
#include <shadowmask_pars_fragment>
void main() {
	#include <logdepthbuf_fragment>
	gl_FragColor = vec4( color, opacity * ( 1.0 - getShadowMask() ) );
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
}`,tg=`uniform float rotation;
uniform vec2 center;
#include <common>
#include <uv_pars_vertex>
#include <fog_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	vec4 mvPosition = modelViewMatrix[ 3 ];
	vec2 scale = vec2( length( modelMatrix[ 0 ].xyz ), length( modelMatrix[ 1 ].xyz ) );
	#ifndef USE_SIZEATTENUATION
		bool isPerspective = isPerspectiveMatrix( projectionMatrix );
		if ( isPerspective ) scale *= - mvPosition.z;
	#endif
	vec2 alignedPosition = ( position.xy - ( center - vec2( 0.5 ) ) ) * scale;
	vec2 rotatedPosition;
	rotatedPosition.x = cos( rotation ) * alignedPosition.x - sin( rotation ) * alignedPosition.y;
	rotatedPosition.y = sin( rotation ) * alignedPosition.x + cos( rotation ) * alignedPosition.y;
	mvPosition.xy += rotatedPosition;
	gl_Position = projectionMatrix * mvPosition;
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <fog_vertex>
}`,eg=`uniform vec3 diffuse;
uniform float opacity;
#include <common>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <fog_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	vec3 outgoingLight = vec3( 0.0 );
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	outgoingLight = diffuseColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
}`,Vt={alphahash_fragment:Sp,alphahash_pars_fragment:Mp,alphamap_fragment:wp,alphamap_pars_fragment:Ep,alphatest_fragment:Tp,alphatest_pars_fragment:Ap,aomap_fragment:Rp,aomap_pars_fragment:Cp,batching_pars_vertex:Pp,batching_vertex:Ip,begin_vertex:Lp,beginnormal_vertex:Np,bsdfs:Dp,iridescence_fragment:Up,bumpmap_pars_fragment:Fp,clipping_planes_fragment:Op,clipping_planes_pars_fragment:Bp,clipping_planes_pars_vertex:zp,clipping_planes_vertex:kp,color_fragment:Gp,color_pars_fragment:Hp,color_pars_vertex:Vp,color_vertex:Wp,common:Xp,cube_uv_reflection_fragment:qp,defaultnormal_vertex:Yp,displacementmap_pars_vertex:Zp,displacementmap_vertex:$p,emissivemap_fragment:Jp,emissivemap_pars_fragment:Kp,colorspace_fragment:jp,colorspace_pars_fragment:Qp,envmap_fragment:t0,envmap_common_pars_fragment:e0,envmap_pars_fragment:i0,envmap_pars_vertex:n0,envmap_physical_pars_fragment:p0,envmap_vertex:s0,fog_vertex:r0,fog_pars_vertex:a0,fog_fragment:o0,fog_pars_fragment:l0,gradientmap_pars_fragment:h0,lightmap_pars_fragment:c0,lights_lambert_fragment:u0,lights_lambert_pars_fragment:d0,lights_pars_begin:f0,lights_toon_fragment:m0,lights_toon_pars_fragment:g0,lights_phong_fragment:x0,lights_phong_pars_fragment:_0,lights_physical_fragment:y0,lights_physical_pars_fragment:v0,lights_fragment_begin:b0,lights_fragment_maps:S0,lights_fragment_end:M0,lightprobes_pars_fragment:w0,logdepthbuf_fragment:E0,logdepthbuf_pars_fragment:T0,logdepthbuf_pars_vertex:A0,logdepthbuf_vertex:R0,map_fragment:C0,map_pars_fragment:P0,map_particle_fragment:I0,map_particle_pars_fragment:L0,metalnessmap_fragment:N0,metalnessmap_pars_fragment:D0,morphinstance_vertex:U0,morphcolor_vertex:F0,morphnormal_vertex:O0,morphtarget_pars_vertex:B0,morphtarget_vertex:z0,normal_fragment_begin:k0,normal_fragment_maps:G0,normal_pars_fragment:H0,normal_pars_vertex:V0,normal_vertex:W0,normalmap_pars_fragment:X0,clearcoat_normal_fragment_begin:q0,clearcoat_normal_fragment_maps:Y0,clearcoat_pars_fragment:Z0,iridescence_pars_fragment:$0,opaque_fragment:J0,packing:K0,premultiplied_alpha_fragment:j0,project_vertex:Q0,dithering_fragment:tm,dithering_pars_fragment:em,roughnessmap_fragment:im,roughnessmap_pars_fragment:nm,shadowmap_pars_fragment:sm,shadowmap_pars_vertex:rm,shadowmap_vertex:am,shadowmask_pars_fragment:om,skinbase_vertex:lm,skinning_pars_vertex:hm,skinning_vertex:cm,skinnormal_vertex:um,specularmap_fragment:dm,specularmap_pars_fragment:fm,tonemapping_fragment:pm,tonemapping_pars_fragment:mm,transmission_fragment:gm,transmission_pars_fragment:xm,uv_pars_fragment:_m,uv_pars_vertex:ym,uv_vertex:vm,worldpos_vertex:bm,background_vert:Sm,background_frag:Mm,backgroundCube_vert:wm,backgroundCube_frag:Em,cube_vert:Tm,cube_frag:Am,depth_vert:Rm,depth_frag:Cm,distance_vert:Pm,distance_frag:Im,equirect_vert:Lm,equirect_frag:Nm,linedashed_vert:Dm,linedashed_frag:Um,meshbasic_vert:Fm,meshbasic_frag:Om,meshlambert_vert:Bm,meshlambert_frag:zm,meshmatcap_vert:km,meshmatcap_frag:Gm,meshnormal_vert:Hm,meshnormal_frag:Vm,meshphong_vert:Wm,meshphong_frag:Xm,meshphysical_vert:qm,meshphysical_frag:Ym,meshtoon_vert:Zm,meshtoon_frag:$m,points_vert:Jm,points_frag:Km,shadow_vert:jm,shadow_frag:Qm,sprite_vert:tg,sprite_frag:eg},ut={common:{diffuse:{value:new Gt(16777215)},opacity:{value:1},map:{value:null},mapTransform:{value:new Ot},alphaMap:{value:null},alphaMapTransform:{value:new Ot},alphaTest:{value:0}},specularmap:{specularMap:{value:null},specularMapTransform:{value:new Ot}},envmap:{envMap:{value:null},envMapRotation:{value:new Ot},reflectivity:{value:1},ior:{value:1.5},refractionRatio:{value:0.98},dfgLUT:{value:null}},aomap:{aoMap:{value:null},aoMapIntensity:{value:1},aoMapTransform:{value:new Ot}},lightmap:{lightMap:{value:null},lightMapIntensity:{value:1},lightMapTransform:{value:new Ot}},bumpmap:{bumpMap:{value:null},bumpMapTransform:{value:new Ot},bumpScale:{value:1}},normalmap:{normalMap:{value:null},normalMapTransform:{value:new Ot},normalScale:{value:new Ft(1,1)}},displacementmap:{displacementMap:{value:null},displacementMapTransform:{value:new Ot},displacementScale:{value:1},displacementBias:{value:0}},emissivemap:{emissiveMap:{value:null},emissiveMapTransform:{value:new Ot}},metalnessmap:{metalnessMap:{value:null},metalnessMapTransform:{value:new Ot}},roughnessmap:{roughnessMap:{value:null},roughnessMapTransform:{value:new Ot}},gradientmap:{gradientMap:{value:null}},fog:{fogDensity:{value:0.00025},fogNear:{value:1},fogFar:{value:2000},fogColor:{value:new Gt(16777215)}},lights:{ambientLightColor:{value:[]},lightProbe:{value:[]},directionalLights:{value:[],properties:{direction:{},color:{}}},directionalLightShadows:{value:[],properties:{shadowIntensity:1,shadowBias:{},shadowNormalBias:{},shadowRadius:{},shadowMapSize:{}}},directionalShadowMatrix:{value:[]},spotLights:{value:[],properties:{color:{},position:{},direction:{},distance:{},coneCos:{},penumbraCos:{},decay:{}}},spotLightShadows:{value:[],properties:{shadowIntensity:1,shadowBias:{},shadowNormalBias:{},shadowRadius:{},shadowMapSize:{}}},spotLightMap:{value:[]},spotLightMatrix:{value:[]},pointLights:{value:[],properties:{color:{},position:{},decay:{},distance:{}}},pointLightShadows:{value:[],properties:{shadowIntensity:1,shadowBias:{},shadowNormalBias:{},shadowRadius:{},shadowMapSize:{},shadowCameraNear:{},shadowCameraFar:{}}},pointShadowMatrix:{value:[]},hemisphereLights:{value:[],properties:{direction:{},skyColor:{},groundColor:{}}},rectAreaLights:{value:[],properties:{color:{},position:{},width:{},height:{}}},ltc_1:{value:null},ltc_2:{value:null},probesSH:{value:null},probesMin:{value:new w},probesMax:{value:new w},probesResolution:{value:new w}},points:{diffuse:{value:new Gt(16777215)},opacity:{value:1},size:{value:1},scale:{value:1},map:{value:null},alphaMap:{value:null},alphaMapTransform:{value:new Ot},alphaTest:{value:0},uvTransform:{value:new Ot}},sprite:{diffuse:{value:new Gt(16777215)},opacity:{value:1},center:{value:new Ft(0.5,0.5)},rotation:{value:0},map:{value:null},mapTransform:{value:new Ot},alphaMap:{value:null},alphaMapTransform:{value:new Ot},alphaTest:{value:0}}},Ii={basic:{uniforms:Ye([ut.common,ut.specularmap,ut.envmap,ut.aomap,ut.lightmap,ut.fog]),vertexShader:Vt.meshbasic_vert,fragmentShader:Vt.meshbasic_frag},lambert:{uniforms:Ye([ut.common,ut.specularmap,ut.envmap,ut.aomap,ut.lightmap,ut.emissivemap,ut.bumpmap,ut.normalmap,ut.displacementmap,ut.fog,ut.lights,{emissive:{value:new Gt(0)},envMapIntensity:{value:1}}]),vertexShader:Vt.meshlambert_vert,fragmentShader:Vt.meshlambert_frag},phong:{uniforms:Ye([ut.common,ut.specularmap,ut.envmap,ut.aomap,ut.lightmap,ut.emissivemap,ut.bumpmap,ut.normalmap,ut.displacementmap,ut.fog,ut.lights,{emissive:{value:new Gt(0)},specular:{value:new Gt(1118481)},shininess:{value:30},envMapIntensity:{value:1}}]),vertexShader:Vt.meshphong_vert,fragmentShader:Vt.meshphong_frag},standard:{uniforms:Ye([ut.common,ut.envmap,ut.aomap,ut.lightmap,ut.emissivemap,ut.bumpmap,ut.normalmap,ut.displacementmap,ut.roughnessmap,ut.metalnessmap,ut.fog,ut.lights,{emissive:{value:new Gt(0)},roughness:{value:1},metalness:{value:0},envMapIntensity:{value:1}}]),vertexShader:Vt.meshphysical_vert,fragmentShader:Vt.meshphysical_frag},toon:{uniforms:Ye([ut.common,ut.aomap,ut.lightmap,ut.emissivemap,ut.bumpmap,ut.normalmap,ut.displacementmap,ut.gradientmap,ut.fog,ut.lights,{emissive:{value:new Gt(0)}}]),vertexShader:Vt.meshtoon_vert,fragmentShader:Vt.meshtoon_frag},matcap:{uniforms:Ye([ut.common,ut.bumpmap,ut.normalmap,ut.displacementmap,ut.fog,{matcap:{value:null}}]),vertexShader:Vt.meshmatcap_vert,fragmentShader:Vt.meshmatcap_frag},points:{uniforms:Ye([ut.points,ut.fog]),vertexShader:Vt.points_vert,fragmentShader:Vt.points_frag},dashed:{uniforms:Ye([ut.common,ut.fog,{scale:{value:1},dashSize:{value:1},totalSize:{value:2}}]),vertexShader:Vt.linedashed_vert,fragmentShader:Vt.linedashed_frag},depth:{uniforms:Ye([ut.common,ut.displacementmap]),vertexShader:Vt.depth_vert,fragmentShader:Vt.depth_frag},normal:{uniforms:Ye([ut.common,ut.bumpmap,ut.normalmap,ut.displacementmap,{opacity:{value:1}}]),vertexShader:Vt.meshnormal_vert,fragmentShader:Vt.meshnormal_frag},sprite:{uniforms:Ye([ut.sprite,ut.fog]),vertexShader:Vt.sprite_vert,fragmentShader:Vt.sprite_frag},background:{uniforms:{uvTransform:{value:new Ot},t2D:{value:null},backgroundIntensity:{value:1}},vertexShader:Vt.background_vert,fragmentShader:Vt.background_frag},backgroundCube:{uniforms:{envMap:{value:null},backgroundBlurriness:{value:0},backgroundIntensity:{value:1},backgroundRotation:{value:new Ot}},vertexShader:Vt.backgroundCube_vert,fragmentShader:Vt.backgroundCube_frag},cube:{uniforms:{tCube:{value:null},tFlip:{value:-1},opacity:{value:1}},vertexShader:Vt.cube_vert,fragmentShader:Vt.cube_frag},equirect:{uniforms:{tEquirect:{value:null}},vertexShader:Vt.equirect_vert,fragmentShader:Vt.equirect_frag},distance:{uniforms:Ye([ut.common,ut.displacementmap,{referencePosition:{value:new w},nearDistance:{value:1},farDistance:{value:1000}}]),vertexShader:Vt.distance_vert,fragmentShader:Vt.distance_frag},shadow:{uniforms:Ye([ut.lights,ut.fog,{color:{value:new Gt(0)},opacity:{value:1}}]),vertexShader:Vt.shadow_vert,fragmentShader:Vt.shadow_frag}};Ii.physical={uniforms:Ye([Ii.standard.uniforms,{clearcoat:{value:0},clearcoatMap:{value:null},clearcoatMapTransform:{value:new Ot},clearcoatNormalMap:{value:null},clearcoatNormalMapTransform:{value:new Ot},clearcoatNormalScale:{value:new Ft(1,1)},clearcoatRoughness:{value:0},clearcoatRoughnessMap:{value:null},clearcoatRoughnessMapTransform:{value:new Ot},dispersion:{value:0},iridescence:{value:0},iridescenceMap:{value:null},iridescenceMapTransform:{value:new Ot},iridescenceIOR:{value:1.3},iridescenceThicknessMinimum:{value:100},iridescenceThicknessMaximum:{value:400},iridescenceThicknessMap:{value:null},iridescenceThicknessMapTransform:{value:new Ot},sheen:{value:0},sheenColor:{value:new Gt(0)},sheenColorMap:{value:null},sheenColorMapTransform:{value:new Ot},sheenRoughness:{value:1},sheenRoughnessMap:{value:null},sheenRoughnessMapTransform:{value:new Ot},transmission:{value:0},transmissionMap:{value:null},transmissionMapTransform:{value:new Ot},transmissionSamplerSize:{value:new Ft},transmissionSamplerMap:{value:null},thickness:{value:0},thicknessMap:{value:null},thicknessMapTransform:{value:new Ot},attenuationDistance:{value:0},attenuationColor:{value:new Gt(0)},specularColor:{value:new Gt(1,1,1)},specularColorMap:{value:null},specularColorMapTransform:{value:new Ot},specularIntensity:{value:1},specularIntensityMap:{value:null},specularIntensityMapTransform:{value:new Ot},anisotropyVector:{value:new Ft},anisotropyMap:{value:null},anisotropyMapTransform:{value:new Ot}}]),vertexShader:Vt.meshphysical_vert,fragmentShader:Vt.meshphysical_frag};var Zr={r:0,b:0,g:0},ig=new Ut,Zu=new Ot;Zu.set(-1,0,0,0,1,0,0,0,1);function ng(t,e,i,n,s,r){let a=new Gt(0),o=s===!0?0:1,l,h,u=null,d=0,c=null;function p(R){let A=R.isScene===!0?R.background:null;if(A&&A.isTexture){let b=R.backgroundBlurriness>0;A=e.get(A,b)}return A}function y(R){let A=!1,b=p(R);if(b===null)m(a,o);else if(b&&b.isColor)m(b,1),A=!0;let E=t.xr.getEnvironmentBlendMode();if(E==="additive")i.buffers.color.setClear(0,0,0,1,r);else if(E==="alpha-blend")i.buffers.color.setClear(0,0,0,0,r);if(t.autoClear||A)i.buffers.depth.setTest(!0),i.buffers.depth.setMask(!0),i.buffers.color.setMask(!0),t.clear(t.autoClearColor,t.autoClearDepth,t.autoClearStencil)}function M(R,A){let b=p(A);if(b&&(b.isCubeTexture||b.mapping===Es)){if(h===void 0)h=new Ae(new on(1,1,1),new Oe({name:"BackgroundCubeMaterial",uniforms:An(Ii.backgroundCube.uniforms),vertexShader:Ii.backgroundCube.vertexShader,fragmentShader:Ii.backgroundCube.fragmentShader,side:qe,depthTest:!1,depthWrite:!1,fog:!1,allowOverride:!1})),h.geometry.deleteAttribute("normal"),h.geometry.deleteAttribute("uv"),h.onBeforeRender=function(E,T,P){this.matrixWorld.copyPosition(P.matrixWorld)},Object.defineProperty(h.material,"envMap",{get:function(){return this.uniforms.envMap.value}}),n.update(h);if(h.material.uniforms.envMap.value=b,h.material.uniforms.backgroundBlurriness.value=A.backgroundBlurriness,h.material.uniforms.backgroundIntensity.value=A.backgroundIntensity,h.material.uniforms.backgroundRotation.value.setFromMatrix4(ig.makeRotationFromEuler(A.backgroundRotation)).transpose(),b.isCubeTexture&&b.isRenderTargetTexture===!1)h.material.uniforms.backgroundRotation.value.premultiply(Zu);if(h.material.toneMapped=$t.getTransfer(b.colorSpace)!==de,u!==b||d!==b.version||c!==t.toneMapping)h.material.needsUpdate=!0,u=b,d=b.version,c=t.toneMapping;h.layers.enableAll(),R.unshift(h,h.geometry,h.material,0,0,null)}else if(b&&b.isTexture){if(l===void 0)l=new Ae(new Tn(2,2),new Oe({name:"BackgroundMaterial",uniforms:An(Ii.background.uniforms),vertexShader:Ii.background.vertexShader,fragmentShader:Ii.background.fragmentShader,side:Kn,depthTest:!1,depthWrite:!1,fog:!1,allowOverride:!1})),l.geometry.deleteAttribute("normal"),Object.defineProperty(l.material,"map",{get:function(){return this.uniforms.t2D.value}}),n.update(l);if(l.material.uniforms.t2D.value=b,l.material.uniforms.backgroundIntensity.value=A.backgroundIntensity,l.material.toneMapped=$t.getTransfer(b.colorSpace)!==de,b.matrixAutoUpdate===!0)b.updateMatrix();if(l.material.uniforms.uvTransform.value.copy(b.matrix),u!==b||d!==b.version||c!==t.toneMapping)l.material.needsUpdate=!0,u=b,d=b.version,c=t.toneMapping;l.layers.enableAll(),R.unshift(l,l.geometry,l.material,0,0,null)}}function m(R,A){R.getRGB(Zr,Qo(t)),i.buffers.color.setClear(Zr.r,Zr.g,Zr.b,A,r)}function f(){if(h!==void 0)h.geometry.dispose(),h.material.dispose(),h=void 0;if(l!==void 0)l.geometry.dispose(),l.material.dispose(),l=void 0}return{getClearColor:function(){return a},setClearColor:function(R,A=1){a.set(R),o=A,m(a,o)},getClearAlpha:function(){return o},setClearAlpha:function(R){o=R,m(a,o)},render:y,addToRenderList:M,dispose:f}}function sg(t,e){let i=t.getParameter(t.MAX_VERTEX_ATTRIBS),n={},s=c(null),r=s,a=!1;function o(C,G,J,k,q){let W=!1,O=d(C,k,J,G);if(r!==O)r=O,h(r.object);if(W=p(C,k,J,q),W)y(C,k,J,q);if(q!==null)e.update(q,t.ELEMENT_ARRAY_BUFFER);if(W||a){if(a=!1,b(C,G,J,k),q!==null)t.bindBuffer(t.ELEMENT_ARRAY_BUFFER,e.get(q).buffer)}}function l(){return t.createVertexArray()}function h(C){return t.bindVertexArray(C)}function u(C){return t.deleteVertexArray(C)}function d(C,G,J,k){let q=k.wireframe===!0,W=n[G.id];if(W===void 0)W={},n[G.id]=W;let O=C.isInstancedMesh===!0?C.id:0,Q=W[O];if(Q===void 0)Q={},W[O]=Q;let et=Q[J.id];if(et===void 0)et={},Q[J.id]=et;let lt=et[q];if(lt===void 0)lt=c(l()),et[q]=lt;return lt}function c(C){let G=[],J=[],k=[];for(let q=0;q<i;q++)G[q]=0,J[q]=0,k[q]=0;return{geometry:null,program:null,wireframe:!1,newAttributes:G,enabledAttributes:J,attributeDivisors:k,object:C,attributes:{},index:null}}function p(C,G,J,k){let q=r.attributes,W=G.attributes,O=0,Q=J.getAttributes();for(let et in Q)if(Q[et].location>=0){let wt=q[et],Mt=W[et];if(Mt===void 0){if(et==="instanceMatrix"&&C.instanceMatrix)Mt=C.instanceMatrix;if(et==="instanceColor"&&C.instanceColor)Mt=C.instanceColor}if(wt===void 0)return!0;if(wt.attribute!==Mt)return!0;if(Mt&&wt.data!==Mt.data)return!0;O++}if(r.attributesNum!==O)return!0;if(r.index!==k)return!0;return!1}function y(C,G,J,k){let q={},W=G.attributes,O=0,Q=J.getAttributes();for(let et in Q)if(Q[et].location>=0){let wt=W[et];if(wt===void 0){if(et==="instanceMatrix"&&C.instanceMatrix)wt=C.instanceMatrix;if(et==="instanceColor"&&C.instanceColor)wt=C.instanceColor}let Mt={};if(Mt.attribute=wt,wt&&wt.data)Mt.data=wt.data;q[et]=Mt,O++}r.attributes=q,r.attributesNum=O,r.index=k}function M(){let C=r.newAttributes;for(let G=0,J=C.length;G<J;G++)C[G]=0}function m(C){f(C,0)}function f(C,G){let J=r.newAttributes,k=r.enabledAttributes,q=r.attributeDivisors;if(J[C]=1,k[C]===0)t.enableVertexAttribArray(C),k[C]=1;if(q[C]!==G)t.vertexAttribDivisor(C,G),q[C]=G}function R(){let C=r.newAttributes,G=r.enabledAttributes;for(let J=0,k=G.length;J<k;J++)if(G[J]!==C[J])t.disableVertexAttribArray(J),G[J]=0}function A(C,G,J,k,q,W,O){if(O===!0)t.vertexAttribIPointer(C,G,J,q,W);else t.vertexAttribPointer(C,G,J,k,q,W)}function b(C,G,J,k){M();let q=k.attributes,W=J.getAttributes(),O=G.defaultAttributeValues;for(let Q in W){let et=W[Q];if(et.location>=0){let lt=q[Q];if(lt===void 0){if(Q==="instanceMatrix"&&C.instanceMatrix)lt=C.instanceMatrix;if(Q==="instanceColor"&&C.instanceColor)lt=C.instanceColor}if(lt!==void 0){let wt=lt.normalized,Mt=lt.itemSize,ve=e.get(lt);if(ve===void 0)continue;let{buffer:he,type:Z,bytesPerElement:rt}=ve,xt=Z===t.INT||Z===t.UNSIGNED_INT||lt.gpuType===ro;if(lt.isInterleavedBufferAttribute){let _t=lt.data,Nt=_t.stride,jt=lt.offset;if(_t.isInstancedInterleavedBuffer){for(let qt=0;qt<et.locationSize;qt++)f(et.location+qt,_t.meshPerAttribute);if(C.isInstancedMesh!==!0&&k._maxInstanceCount===void 0)k._maxInstanceCount=_t.meshPerAttribute*_t.count}else for(let qt=0;qt<et.locationSize;qt++)m(et.location+qt);t.bindBuffer(t.ARRAY_BUFFER,he);for(let qt=0;qt<et.locationSize;qt++)A(et.location+qt,Mt/et.locationSize,Z,wt,Nt*rt,(jt+Mt/et.locationSize*qt)*rt,xt)}else{if(lt.isInstancedBufferAttribute){for(let _t=0;_t<et.locationSize;_t++)f(et.location+_t,lt.meshPerAttribute);if(C.isInstancedMesh!==!0&&k._maxInstanceCount===void 0)k._maxInstanceCount=lt.meshPerAttribute*lt.count}else for(let _t=0;_t<et.locationSize;_t++)m(et.location+_t);t.bindBuffer(t.ARRAY_BUFFER,he);for(let _t=0;_t<et.locationSize;_t++)A(et.location+_t,Mt/et.locationSize,Z,wt,Mt*rt,Mt/et.locationSize*_t*rt,xt)}}else if(O!==void 0){let wt=O[Q];if(wt!==void 0)switch(wt.length){case 2:t.vertexAttrib2fv(et.location,wt);break;case 3:t.vertexAttrib3fv(et.location,wt);break;case 4:t.vertexAttrib4fv(et.location,wt);break;default:t.vertexAttrib1fv(et.location,wt)}}}}R()}function E(){S();for(let C in n){let G=n[C];for(let J in G){let k=G[J];for(let q in k){let W=k[q];for(let O in W)u(W[O].object),delete W[O];delete k[q]}}delete n[C]}}function T(C){if(n[C.id]===void 0)return;let G=n[C.id];for(let J in G){let k=G[J];for(let q in k){let W=k[q];for(let O in W)u(W[O].object),delete W[O];delete k[q]}}delete n[C.id]}function P(C){for(let G in n){let J=n[G];for(let k in J){let q=J[k];if(q[C.id]===void 0)continue;let W=q[C.id];for(let O in W)u(W[O].object),delete W[O];delete q[C.id]}}}function x(C){for(let G in n){let J=n[G],k=C.isInstancedMesh===!0?C.id:0,q=J[k];if(q===void 0)continue;for(let W in q){let O=q[W];for(let Q in O)u(O[Q].object),delete O[Q];delete q[W]}if(delete J[k],Object.keys(J).length===0)delete n[G]}}function S(){if(V(),a=!0,r===s)return;r=s,h(r.object)}function V(){s.geometry=null,s.program=null,s.wireframe=!1}return{setup:o,reset:S,resetDefaultState:V,dispose:E,releaseStatesOfGeometry:T,releaseStatesOfObject:x,releaseStatesOfProgram:P,initAttributes:M,enableAttribute:m,disableUnusedAttributes:R}}function rg(t,e,i){let n;function s(l){n=l}function r(l,h){t.drawArrays(n,l,h),i.update(h,n,1)}function a(l,h,u){if(u===0)return;t.drawArraysInstanced(n,l,h,u),i.update(h,n,u)}function o(l,h,u){if(u===0)return;e.get("WEBGL_multi_draw").multiDrawArraysWEBGL(n,l,0,h,0,u);let c=0;for(let p=0;p<u;p++)c+=h[p];i.update(c,n,1)}this.setMode=s,this.render=r,this.renderInstances=a,this.renderMultiDraw=o}function ag(t,e,i,n){let s;function r(){if(s!==void 0)return s;if(e.has("EXT_texture_filter_anisotropic")===!0){let P=e.get("EXT_texture_filter_anisotropic");s=t.getParameter(P.MAX_TEXTURE_MAX_ANISOTROPY_EXT)}else s=0;return s}function a(P){if(P!==Ci&&n.convert(P)!==t.getParameter(t.IMPLEMENTATION_COLOR_READ_FORMAT))return!1;return!0}function o(P){let x=P===Hi&&(e.has("EXT_color_buffer_half_float")||e.has("EXT_color_buffer_float"));if(P!==Mi&&n.convert(P)!==t.getParameter(t.IMPLEMENTATION_COLOR_READ_TYPE)&&P!==Gi&&!x)return!1;return!0}function l(P){if(P==="highp"){if(t.getShaderPrecisionFormat(t.VERTEX_SHADER,t.HIGH_FLOAT).precision>0&&t.getShaderPrecisionFormat(t.FRAGMENT_SHADER,t.HIGH_FLOAT).precision>0)return"highp";P="mediump"}if(P==="mediump"){if(t.getShaderPrecisionFormat(t.VERTEX_SHADER,t.MEDIUM_FLOAT).precision>0&&t.getShaderPrecisionFormat(t.FRAGMENT_SHADER,t.MEDIUM_FLOAT).precision>0)return"mediump"}return"lowp"}let h=i.precision!==void 0?i.precision:"highp",u=l(h);if(u!==h)Pt("WebGLRenderer:",h,"not supported, using",u,"instead."),h=u;let d=i.logarithmicDepthBuffer===!0,c=i.reversedDepthBuffer===!0&&e.has("EXT_clip_control");if(i.reversedDepthBuffer===!0&&c===!1)Pt("WebGLRenderer: Unable to use reversed depth buffer due to missing EXT_clip_control extension. Fallback to default depth buffer.");let p=t.getParameter(t.MAX_TEXTURE_IMAGE_UNITS),y=t.getParameter(t.MAX_VERTEX_TEXTURE_IMAGE_UNITS),M=t.getParameter(t.MAX_TEXTURE_SIZE),m=t.getParameter(t.MAX_CUBE_MAP_TEXTURE_SIZE),f=t.getParameter(t.MAX_VERTEX_ATTRIBS),R=t.getParameter(t.MAX_VERTEX_UNIFORM_VECTORS),A=t.getParameter(t.MAX_VARYING_VECTORS),b=t.getParameter(t.MAX_FRAGMENT_UNIFORM_VECTORS),E=t.getParameter(t.MAX_SAMPLES),T=t.getParameter(t.SAMPLES);return{isWebGL2:!0,getMaxAnisotropy:r,getMaxPrecision:l,textureFormatReadable:a,textureTypeReadable:o,precision:h,logarithmicDepthBuffer:d,reversedDepthBuffer:c,maxTextures:p,maxVertexTextures:y,maxTextureSize:M,maxCubemapSize:m,maxAttributes:f,maxVertexUniforms:R,maxVaryings:A,maxFragmentUniforms:b,maxSamples:E,samples:T}}function og(t){let e=this,i=null,n=0,s=!1,r=!1,a=new zi,o=new Ot,l={value:null,needsUpdate:!1};this.uniform=l,this.numPlanes=0,this.numIntersection=0,this.init=function(d,c){let p=d.length!==0||c||n!==0||s;return s=c,n=d.length,p},this.beginShadows=function(){r=!0,u(null)},this.endShadows=function(){r=!1},this.setGlobalState=function(d,c){i=u(d,c,0)},this.setState=function(d,c,p){let{clippingPlanes:y,clipIntersection:M,clipShadows:m}=d,f=t.get(d);if(!s||y===null||y.length===0||r&&!m)if(r)u(null);else h();else{let R=r?0:n,A=R*4,b=f.clippingState||null;l.value=b,b=u(y,c,A,p);for(let E=0;E!==A;++E)b[E]=i[E];f.clippingState=b,this.numIntersection=M?this.numPlanes:0,this.numPlanes+=R}};function h(){if(l.value!==i)l.value=i,l.needsUpdate=n>0;e.numPlanes=n,e.numIntersection=0}function u(d,c,p,y){let M=d!==null?d.length:0,m=null;if(M!==0){if(m=l.value,y!==!0||m===null){let f=p+M*4,R=c.matrixWorldInverse;if(o.getNormalMatrix(R),m===null||m.length<f)m=new Float32Array(f);for(let A=0,b=p;A!==M;++A,b+=4)a.copy(d[A]).applyMatrix4(R,o),a.normal.toArray(m,b),m[b+3]=a.constant}l.value=m,l.needsUpdate=!0}return e.numPlanes=M,e.numIntersection=0,m}}var ln=4,Eu=[0.125,0.215,0.35,0.446,0.526,0.582],In=20,lg=256,Ns=new Yr,Tu=new Gt,yl=null,vl=0,bl=0,Sl=!1,hg=new w;class El{constructor(t){this._renderer=t,this._pingPongRenderTarget=null,this._lodMax=0,this._cubeSize=0,this._sizeLods=[],this._sigmas=[],this._lodMeshes=[],this._backgroundBox=null,this._cubemapMaterial=null,this._equirectMaterial=null,this._blurMaterial=null,this._ggxMaterial=null}fromScene(t,e=0,i=0.1,n=100,s={}){let{size:r=256,position:a=hg}=s;yl=this._renderer.getRenderTarget(),vl=this._renderer.getActiveCubeFace(),bl=this._renderer.getActiveMipmapLevel(),Sl=this._renderer.xr.enabled,this._renderer.xr.enabled=!1,this._setSize(r);let o=this._allocateTargets();if(o.depthBuffer=!0,this._sceneToCubeUV(t,i,n,o,a),e>0)this._blur(o,0,0,e);return this._applyPMREM(o),this._cleanup(o),o}fromEquirectangular(t,e=null){return this._fromTexture(t,e)}fromCubemap(t,e=null){return this._fromTexture(t,e)}compileCubemapShader(){if(this._cubemapMaterial===null)this._cubemapMaterial=Cu(),this._compileMaterial(this._cubemapMaterial)}compileEquirectangularShader(){if(this._equirectMaterial===null)this._equirectMaterial=Ru(),this._compileMaterial(this._equirectMaterial)}dispose(){if(this._dispose(),this._cubemapMaterial!==null)this._cubemapMaterial.dispose();if(this._equirectMaterial!==null)this._equirectMaterial.dispose();if(this._backgroundBox!==null)this._backgroundBox.geometry.dispose(),this._backgroundBox.material.dispose()}_setSize(t){this._lodMax=Math.floor(Math.log2(t)),this._cubeSize=Math.pow(2,this._lodMax)}_dispose(){if(this._blurMaterial!==null)this._blurMaterial.dispose();if(this._ggxMaterial!==null)this._ggxMaterial.dispose();if(this._pingPongRenderTarget!==null)this._pingPongRenderTarget.dispose();for(let t=0;t<this._lodMeshes.length;t++)this._lodMeshes[t].geometry.dispose()}_cleanup(t){this._renderer.setRenderTarget(yl,vl,bl),this._renderer.xr.enabled=Sl,t.scissorTest=!1,ss(t,0,0,t.width,t.height)}_fromTexture(t,e){if(t.mapping===Qn||t.mapping===vn)this._setSize(t.image.length===0?16:t.image[0].width||t.image[0].image.width);else this._setSize(t.image.width/4);yl=this._renderer.getRenderTarget(),vl=this._renderer.getActiveCubeFace(),bl=this._renderer.getActiveMipmapLevel(),Sl=this._renderer.xr.enabled,this._renderer.xr.enabled=!1;let i=e||this._allocateTargets();return this._textureToCubeUV(t,i),this._applyPMREM(i),this._cleanup(i),i}_allocateTargets(){let t=3*Math.max(this._cubeSize,112),e=4*this._cubeSize,i={magFilter:je,minFilter:je,generateMipmaps:!1,type:Hi,format:Ci,colorSpace:Vo,depthBuffer:!1},n=Au(t,e,i);if(this._pingPongRenderTarget===null||this._pingPongRenderTarget.width!==t||this._pingPongRenderTarget.height!==e){if(this._pingPongRenderTarget!==null)this._dispose();this._pingPongRenderTarget=Au(t,e,i);let{_lodMax:s}=this;({lodMeshes:this._lodMeshes,sizeLods:this._sizeLods,sigmas:this._sigmas}=cg(s)),this._blurMaterial=dg(s,t,e),this._ggxMaterial=ug(s,t,e)}return n}_compileMaterial(t){let e=new Ae(new Qe,t);this._renderer.compile(e,Ns)}_sceneToCubeUV(t,e,i,n,s){let o=new Ze(90,1,e,i),l=[1,-1,1,1,1,1],h=[1,1,1,-1,-1,-1],u=this._renderer,{autoClear:d,toneMapping:c}=u;if(u.getClearColor(Tu),u.toneMapping=Si,u.autoClear=!1,u.state.buffers.depth.getReversed())u.setRenderTarget(n),u.clearDepth(),u.setRenderTarget(null);if(this._backgroundBox===null)this._backgroundBox=new Ae(new on,new Fr({name:"PMREM.Background",side:qe,depthWrite:!1,depthTest:!1}));let y=this._backgroundBox,M=y.material,m=!1,f=t.background;if(f){if(f.isColor)M.color.copy(f),t.background=null,m=!0}else M.color.copy(Tu),m=!0;for(let R=0;R<6;R++){let A=R%3;if(A===0)o.up.set(0,l[R],0),o.position.set(s.x,s.y,s.z),o.lookAt(s.x+h[R],s.y,s.z);else if(A===1)o.up.set(0,0,l[R]),o.position.set(s.x,s.y,s.z),o.lookAt(s.x,s.y+h[R],s.z);else o.up.set(0,l[R],0),o.position.set(s.x,s.y,s.z),o.lookAt(s.x,s.y,s.z+h[R]);let b=this._cubeSize;if(ss(n,A*b,R>2?b:0,b,b),u.setRenderTarget(n),m)u.render(y,o);u.render(t,o)}u.toneMapping=c,u.autoClear=d,t.background=f}_textureToCubeUV(t,e){let i=this._renderer,n=t.mapping===Qn||t.mapping===vn;if(n){if(this._cubemapMaterial===null)this._cubemapMaterial=Cu();this._cubemapMaterial.uniforms.flipEnvMap.value=t.isRenderTargetTexture===!1?-1:1}else if(this._equirectMaterial===null)this._equirectMaterial=Ru();let s=n?this._cubemapMaterial:this._equirectMaterial,r=this._lodMeshes[0];r.material=s;let a=s.uniforms;a.envMap.value=t;let o=this._cubeSize;ss(e,0,0,3*o,2*o),i.setRenderTarget(e),i.render(r,Ns)}_applyPMREM(t){let e=this._renderer,i=e.autoClear;e.autoClear=!1;let n=this._lodMeshes.length;for(let s=1;s<n;s++)this._applyGGXFilter(t,s-1,s);e.autoClear=i}_applyGGXFilter(t,e,i){let n=this._renderer,s=this._pingPongRenderTarget,r=this._ggxMaterial,a=this._lodMeshes[i];a.material=r;let o=r.uniforms,l=i/(this._lodMeshes.length-1),h=e/(this._lodMeshes.length-1),u=Math.sqrt(l*l-h*h),d=0+l*1.25,c=u*d,{_lodMax:p}=this,y=this._sizeLods[i],M=3*y*(i>p-ln?i-p+ln:0),m=4*(this._cubeSize-y);o.envMap.value=t.texture,o.roughness.value=c,o.mipInt.value=p-e,ss(s,M,m,3*y,2*y),n.setRenderTarget(s),n.render(a,Ns),o.envMap.value=s.texture,o.roughness.value=0,o.mipInt.value=p-i,ss(t,M,m,3*y,2*y),n.setRenderTarget(t),n.render(a,Ns)}_blur(t,e,i,n,s){let r=this._pingPongRenderTarget;this._halfBlur(t,r,e,i,n,"latitudinal",s),this._halfBlur(r,t,i,i,n,"longitudinal",s)}_halfBlur(t,e,i,n,s,r,a){let o=this._renderer,l=this._blurMaterial;if(r!=="latitudinal"&&r!=="longitudinal")Dt("blur direction must be either latitudinal or longitudinal!");let h=3,u=this._lodMeshes[n];u.material=l;let d=l.uniforms,c=this._sizeLods[i]-1,p=isFinite(s)?Math.PI/(2*c):2*Math.PI/(2*In-1),y=s/p,M=isFinite(s)?1+Math.floor(h*y):In;if(M>In)Pt(`sigmaRadians, ${s}, is too large and will clip, as it requested ${M} samples when the maximum is set to ${In}`);let m=[],f=0;for(let T=0;T<In;++T){let P=T/y,x=Math.exp(-P*P/2);if(m.push(x),T===0)f+=x;else if(T<M)f+=2*x}for(let T=0;T<m.length;T++)m[T]=m[T]/f;if(d.envMap.value=t.texture,d.samples.value=M,d.weights.value=m,d.latitudinal.value=r==="latitudinal",a)d.poleAxis.value=a;let{_lodMax:R}=this;d.dTheta.value=p,d.mipInt.value=R-i;let A=this._sizeLods[n],b=3*A*(n>R-ln?n-R+ln:0),E=4*(this._cubeSize-A);ss(e,b,E,3*A,2*A),o.setRenderTarget(e),o.render(u,Ns)}}function cg(t){let e=[],i=[],n=[],s=t,r=t-ln+1+Eu.length;for(let a=0;a<r;a++){let o=Math.pow(2,s);e.push(o);let l=1/o;if(a>t-ln)l=Eu[a-t+ln-1];else if(a===0)l=0;i.push(l);let h=1/(o-2),u=-h,d=1+h,c=[u,u,d,u,d,d,u,u,d,d,u,d],p=6,y=6,M=3,m=2,f=1,R=new Float32Array(M*y*p),A=new Float32Array(m*y*p),b=new Float32Array(f*y*p);for(let T=0;T<p;T++){let P=T%3*2/3-1,x=T>2?0:-1,S=[P,x,0,P+0.6666666666666666,x,0,P+0.6666666666666666,x+1,0,P,x,0,P+0.6666666666666666,x+1,0,P,x+1,0];R.set(S,M*y*T),A.set(c,m*y*T);let V=[T,T,T,T,T,T];b.set(V,f*y*T)}let E=new Qe;if(E.setAttribute("position",new Ie(R,M)),E.setAttribute("uv",new Ie(A,m)),E.setAttribute("faceIndex",new Ie(b,f)),n.push(new Ae(E,null)),s>ln)s--}return{lodMeshes:n,sizeLods:e,sigmas:i}}function Au(t,e,i){let n=new pi(t,e,i);return n.texture.mapping=Es,n.texture.name="PMREM.cubeUv",n.scissorTest=!0,n}function ss(t,e,i,n,s){t.viewport.set(e,i,n,s),t.scissor.set(e,i,n,s)}function ug(t,e,i){return new Oe({name:"PMREMGGXConvolution",defines:{GGX_SAMPLES:lg,CUBEUV_TEXEL_WIDTH:1/e,CUBEUV_TEXEL_HEIGHT:1/i,CUBEUV_MAX_MIP:`${t}.0`},uniforms:{envMap:{value:null},roughness:{value:0},mipInt:{value:0}},vertexShader:Jr(),fragmentShader:`

			precision highp float;
			precision highp int;

			varying vec3 vOutputDirection;

			uniform sampler2D envMap;
			uniform float roughness;
			uniform float mipInt;

			#define ENVMAP_TYPE_CUBE_UV
			#include <cube_uv_reflection_fragment>

			#define PI 3.14159265359

			// Van der Corput radical inverse
			float radicalInverse_VdC(uint bits) {
				bits = (bits << 16u) | (bits >> 16u);
				bits = ((bits & 0x55555555u) << 1u) | ((bits & 0xAAAAAAAAu) >> 1u);
				bits = ((bits & 0x33333333u) << 2u) | ((bits & 0xCCCCCCCCu) >> 2u);
				bits = ((bits & 0x0F0F0F0Fu) << 4u) | ((bits & 0xF0F0F0F0u) >> 4u);
				bits = ((bits & 0x00FF00FFu) << 8u) | ((bits & 0xFF00FF00u) >> 8u);
				return float(bits) * 2.3283064365386963e-10; // / 0x100000000
			}

			// Hammersley sequence
			vec2 hammersley(uint i, uint N) {
				return vec2(float(i) / float(N), radicalInverse_VdC(i));
			}

			// GGX VNDF importance sampling (Eric Heitz 2018)
			// "Sampling the GGX Distribution of Visible Normals"
			// https://jcgt.org/published/0007/04/01/
			vec3 importanceSampleGGX_VNDF(vec2 Xi, vec3 V, float roughness) {
				float alpha = roughness * roughness;

				// Section 4.1: Orthonormal basis
				vec3 T1 = vec3(1.0, 0.0, 0.0);
				vec3 T2 = cross(V, T1);

				// Section 4.2: Parameterization of projected area
				float r = sqrt(Xi.x);
				float phi = 2.0 * PI * Xi.y;
				float t1 = r * cos(phi);
				float t2 = r * sin(phi);
				float s = 0.5 * (1.0 + V.z);
				t2 = (1.0 - s) * sqrt(1.0 - t1 * t1) + s * t2;

				// Section 4.3: Reprojection onto hemisphere
				vec3 Nh = t1 * T1 + t2 * T2 + sqrt(max(0.0, 1.0 - t1 * t1 - t2 * t2)) * V;

				// Section 3.4: Transform back to ellipsoid configuration
				return normalize(vec3(alpha * Nh.x, alpha * Nh.y, max(0.0, Nh.z)));
			}

			void main() {
				vec3 N = normalize(vOutputDirection);
				vec3 V = N; // Assume view direction equals normal for pre-filtering

				vec3 prefilteredColor = vec3(0.0);
				float totalWeight = 0.0;

				// For very low roughness, just sample the environment directly
				if (roughness < 0.001) {
					gl_FragColor = vec4(bilinearCubeUV(envMap, N, mipInt), 1.0);
					return;
				}

				// Tangent space basis for VNDF sampling
				vec3 up = abs(N.z) < 0.999 ? vec3(0.0, 0.0, 1.0) : vec3(1.0, 0.0, 0.0);
				vec3 tangent = normalize(cross(up, N));
				vec3 bitangent = cross(N, tangent);

				for(uint i = 0u; i < uint(GGX_SAMPLES); i++) {
					vec2 Xi = hammersley(i, uint(GGX_SAMPLES));

					// For PMREM, V = N, so in tangent space V is always (0, 0, 1)
					vec3 H_tangent = importanceSampleGGX_VNDF(Xi, vec3(0.0, 0.0, 1.0), roughness);

					// Transform H back to world space
					vec3 H = normalize(tangent * H_tangent.x + bitangent * H_tangent.y + N * H_tangent.z);
					vec3 L = normalize(2.0 * dot(V, H) * H - V);

					float NdotL = max(dot(N, L), 0.0);

					if(NdotL > 0.0) {
						// Sample environment at fixed mip level
						// VNDF importance sampling handles the distribution filtering
						vec3 sampleColor = bilinearCubeUV(envMap, L, mipInt);

						// Weight by NdotL for the split-sum approximation
						// VNDF PDF naturally accounts for the visible microfacet distribution
						prefilteredColor += sampleColor * NdotL;
						totalWeight += NdotL;
					}
				}

				if (totalWeight > 0.0) {
					prefilteredColor = prefilteredColor / totalWeight;
				}

				gl_FragColor = vec4(prefilteredColor, 1.0);
			}
		`,blending:Ri,depthTest:!1,depthWrite:!1})}function dg(t,e,i){let n=new Float32Array(In),s=new w(0,1,0);return new Oe({name:"SphericalGaussianBlur",defines:{n:In,CUBEUV_TEXEL_WIDTH:1/e,CUBEUV_TEXEL_HEIGHT:1/i,CUBEUV_MAX_MIP:`${t}.0`},uniforms:{envMap:{value:null},samples:{value:1},weights:{value:n},latitudinal:{value:!1},dTheta:{value:0},mipInt:{value:0},poleAxis:{value:s}},vertexShader:Jr(),fragmentShader:`

			precision mediump float;
			precision mediump int;

			varying vec3 vOutputDirection;

			uniform sampler2D envMap;
			uniform int samples;
			uniform float weights[ n ];
			uniform bool latitudinal;
			uniform float dTheta;
			uniform float mipInt;
			uniform vec3 poleAxis;

			#define ENVMAP_TYPE_CUBE_UV
			#include <cube_uv_reflection_fragment>

			vec3 getSample( float theta, vec3 axis ) {

				float cosTheta = cos( theta );
				// Rodrigues' axis-angle rotation
				vec3 sampleDirection = vOutputDirection * cosTheta
					+ cross( axis, vOutputDirection ) * sin( theta )
					+ axis * dot( axis, vOutputDirection ) * ( 1.0 - cosTheta );

				return bilinearCubeUV( envMap, sampleDirection, mipInt );

			}

			void main() {

				vec3 axis = latitudinal ? poleAxis : cross( poleAxis, vOutputDirection );

				if ( all( equal( axis, vec3( 0.0 ) ) ) ) {

					axis = vec3( vOutputDirection.z, 0.0, - vOutputDirection.x );

				}

				axis = normalize( axis );

				gl_FragColor = vec4( 0.0, 0.0, 0.0, 1.0 );
				gl_FragColor.rgb += weights[ 0 ] * getSample( 0.0, axis );

				for ( int i = 1; i < n; i++ ) {

					if ( i >= samples ) {

						break;

					}

					float theta = dTheta * float( i );
					gl_FragColor.rgb += weights[ i ] * getSample( -1.0 * theta, axis );
					gl_FragColor.rgb += weights[ i ] * getSample( theta, axis );

				}

			}
		`,blending:Ri,depthTest:!1,depthWrite:!1})}function Ru(){return new Oe({name:"EquirectangularToCubeUV",uniforms:{envMap:{value:null}},vertexShader:Jr(),fragmentShader:`

			precision mediump float;
			precision mediump int;

			varying vec3 vOutputDirection;

			uniform sampler2D envMap;

			#include <common>

			void main() {

				vec3 outputDirection = normalize( vOutputDirection );
				vec2 uv = equirectUv( outputDirection );

				gl_FragColor = vec4( texture2D ( envMap, uv ).rgb, 1.0 );

			}
		`,blending:Ri,depthTest:!1,depthWrite:!1})}function Cu(){return new Oe({name:"CubemapToCubeUV",uniforms:{envMap:{value:null},flipEnvMap:{value:-1}},vertexShader:Jr(),fragmentShader:`

			precision mediump float;
			precision mediump int;

			uniform float flipEnvMap;

			varying vec3 vOutputDirection;

			uniform samplerCube envMap;

			void main() {

				gl_FragColor = textureCube( envMap, vec3( flipEnvMap * vOutputDirection.x, vOutputDirection.yz ) );

			}
		`,blending:Ri,depthTest:!1,depthWrite:!1})}function Jr(){return`

		precision mediump float;
		precision mediump int;

		attribute float faceIndex;

		varying vec3 vOutputDirection;

		// RH coordinate system; PMREM face-indexing convention
		vec3 getDirection( vec2 uv, float face ) {

			uv = 2.0 * uv - 1.0;

			vec3 direction = vec3( uv, 1.0 );

			if ( face == 0.0 ) {

				direction = direction.zyx; // ( 1, v, u ) pos x

			} else if ( face == 1.0 ) {

				direction = direction.xzy;
				direction.xz *= -1.0; // ( -u, 1, -v ) pos y

			} else if ( face == 2.0 ) {

				direction.x *= -1.0; // ( -u, v, 1 ) pos z

			} else if ( face == 3.0 ) {

				direction = direction.zyx;
				direction.xz *= -1.0; // ( -1, v, -u ) neg x

			} else if ( face == 4.0 ) {

				direction = direction.xzy;
				direction.xy *= -1.0; // ( -u, -1, v ) neg y

			} else if ( face == 5.0 ) {

				direction.z *= -1.0; // ( u, v, -1 ) neg z

			}

			return direction;

		}

		void main() {

			vOutputDirection = getDirection( uv, faceIndex );
			gl_Position = vec4( position, 1.0 );

		}
	`}class Rl extends pi{constructor(t=1,e={}){super(t,t,e);this.isWebGLCubeRenderTarget=!0;let i={width:t,height:t,depth:1},n=[i,i,i,i,i,i];this.texture=new kr(n),this._setTextureOptions(e),this.texture.isRenderTargetTexture=!0}fromEquirectangularTexture(t,e){this.texture.type=e.type,this.texture.colorSpace=e.colorSpace,this.texture.generateMipmaps=e.generateMipmaps,this.texture.minFilter=e.minFilter,this.texture.magFilter=e.magFilter;let i={uniforms:{tEquirect:{value:null}},vertexShader:`

				varying vec3 vWorldDirection;

				vec3 transformDirection( in vec3 dir, in mat4 matrix ) {

					return normalize( ( matrix * vec4( dir, 0.0 ) ).xyz );

				}

				void main() {

					vWorldDirection = transformDirection( position, modelMatrix );

					#include <begin_vertex>
					#include <project_vertex>

				}
			`,fragmentShader:`

				uniform sampler2D tEquirect;

				varying vec3 vWorldDirection;

				#include <common>

				void main() {

					vec3 direction = normalize( vWorldDirection );

					vec2 sampleUV = equirectUv( direction );

					gl_FragColor = texture2D( tEquirect, sampleUV );

				}
			`},n=new on(5,5,5),s=new Oe({name:"CubemapFromEquirect",uniforms:An(i.uniforms),vertexShader:i.vertexShader,fragmentShader:i.fragmentShader,side:qe,blending:Ri});s.uniforms.tEquirect.value=e;let r=new Ae(n,s),a=e.minFilter;if(e.minFilter===bn)e.minFilter=je;return new fl(1,10,this).update(t,r),e.minFilter=a,r.geometry.dispose(),r.material.dispose(),this}clear(t,e=!0,i=!0,n=!0){let s=t.getRenderTarget();for(let r=0;r<6;r++)t.setRenderTarget(this,r),t.clear(e,i,n);t.setRenderTarget(s)}}function fg(t){let e=new WeakMap,i=new WeakMap,n=null;function s(c,p=!1){if(c===null||c===void 0)return null;if(p)return a(c);return r(c)}function r(c){if(c&&c.isTexture){let p=c.mapping;if(p===_r||p===yr)if(e.has(c)){let y=e.get(c).texture;return o(y,c.mapping)}else{let y=c.image;if(y&&y.height>0){let M=new Rl(y.height);return M.fromEquirectangularTexture(t,c),e.set(c,M),c.addEventListener("dispose",h),o(M.texture,c.mapping)}else return null}}return c}function a(c){if(c&&c.isTexture){let p=c.mapping,y=p===_r||p===yr,M=p===Qn||p===vn;if(y||M){let m=i.get(c),f=m!==void 0?m.texture.pmremVersion:0;if(c.isRenderTargetTexture&&c.pmremVersion!==f){if(n===null)n=new El(t);return m=y?n.fromEquirectangular(c,m):n.fromCubemap(c,m),m.texture.pmremVersion=c.pmremVersion,i.set(c,m),m.texture}else if(m!==void 0)return m.texture;else{let R=c.image;if(y&&R&&R.height>0||M&&R&&l(R)){if(n===null)n=new El(t);return m=y?n.fromEquirectangular(c):n.fromCubemap(c),m.texture.pmremVersion=c.pmremVersion,i.set(c,m),c.addEventListener("dispose",u),m.texture}else return null}}}return c}function o(c,p){if(p===_r)c.mapping=Qn;else if(p===yr)c.mapping=vn;return c}function l(c){let p=0,y=6;for(let M=0;M<y;M++)if(c[M]!==void 0)p++;return p===y}function h(c){let p=c.target;p.removeEventListener("dispose",h);let y=e.get(p);if(y!==void 0)e.delete(p),y.dispose()}function u(c){let p=c.target;p.removeEventListener("dispose",u);let y=i.get(p);if(y!==void 0)i.delete(p),y.dispose()}function d(){if(e=new WeakMap,i=new WeakMap,n!==null)n.dispose(),n=null}return{get:s,dispose:d}}function pg(t){let e={};function i(n){if(e[n]!==void 0)return e[n];let s=t.getExtension(n);return e[n]=s,s}return{has:function(n){return i(n)!==null},init:function(){i("EXT_color_buffer_float"),i("WEBGL_clip_cull_distance"),i("OES_texture_float_linear"),i("EXT_color_buffer_half_float"),i("WEBGL_multisampled_render_to_texture"),i("WEBGL_render_shared_exponent")},get:function(n){let s=i(n);if(s===null)yn("WebGLRenderer: "+n+" extension not supported.");return s}}}function mg(t,e,i,n){let s={},r=new WeakMap;function a(d){let c=d.target;if(c.index!==null)e.remove(c.index);for(let y in c.attributes)e.remove(c.attributes[y]);c.removeEventListener("dispose",a),delete s[c.id];let p=r.get(c);if(p)e.remove(p),r.delete(c);if(n.releaseStatesOfGeometry(c),c.isInstancedBufferGeometry===!0)delete c._maxInstanceCount;i.memory.geometries--}function o(d,c){if(s[c.id]===!0)return c;return c.addEventListener("dispose",a),s[c.id]=!0,i.memory.geometries++,c}function l(d){let c=d.attributes;for(let p in c)e.update(c[p],t.ARRAY_BUFFER)}function h(d){let c=[],p=d.index,y=d.attributes.position,M=0;if(y===void 0)return;if(p!==null){let R=p.array;M=p.version;for(let A=0,b=R.length;A<b;A+=3){let E=R[A+0],T=R[A+1],P=R[A+2];c.push(E,T,T,P,P,E)}}else{let R=y.array;M=y.version;for(let A=0,b=R.length/3-1;A<b;A+=3){let E=A+0,T=A+1,P=A+2;c.push(E,T,T,P,P,E)}}let m=new(y.count>=65535?Dr:Nr)(c,1);m.version=M;let f=r.get(d);if(f)e.remove(f);r.set(d,m)}function u(d){let c=r.get(d);if(c){let p=d.index;if(p!==null){if(c.version<p.version)h(d)}}else h(d);return r.get(d)}return{get:o,update:l,getWireframeAttribute:u}}function gg(t,e,i){let n;function s(d){n=d}let r,a;function o(d){r=d.type,a=d.bytesPerElement}function l(d,c){t.drawElements(n,c,r,d*a),i.update(c,n,1)}function h(d,c,p){if(p===0)return;t.drawElementsInstanced(n,c,r,d*a,p),i.update(c,n,p)}function u(d,c,p){if(p===0)return;e.get("WEBGL_multi_draw").multiDrawElementsWEBGL(n,c,0,r,d,0,p);let M=0;for(let m=0;m<p;m++)M+=c[m];i.update(M,n,1)}this.setMode=s,this.setIndex=o,this.render=l,this.renderInstances=h,this.renderMultiDraw=u}function xg(t){let e={geometries:0,textures:0},i={frame:0,calls:0,triangles:0,points:0,lines:0};function n(r,a,o){switch(i.calls++,a){case t.TRIANGLES:i.triangles+=o*(r/3);break;case t.LINES:i.lines+=o*(r/2);break;case t.LINE_STRIP:i.lines+=o*(r-1);break;case t.LINE_LOOP:i.lines+=o*r;break;case t.POINTS:i.points+=o*r;break;default:Dt("WebGLInfo: Unknown draw mode:",a);break}}function s(){i.calls=0,i.triangles=0,i.points=0,i.lines=0}return{memory:e,render:i,programs:null,autoReset:!0,reset:s,update:n}}function _g(t,e,i){let n=new WeakMap,s=new ee;function r(a,o,l){let h=a.morphTargetInfluences,u=o.morphAttributes.position||o.morphAttributes.normal||o.morphAttributes.color,d=u!==void 0?u.length:0,c=n.get(o);if(c===void 0||c.count!==d){let S=function(){P.dispose(),n.delete(o),o.removeEventListener("dispose",S)};if(c!==void 0)c.texture.dispose();let p=o.morphAttributes.position!==void 0,y=o.morphAttributes.normal!==void 0,M=o.morphAttributes.color!==void 0,m=o.morphAttributes.position||[],f=o.morphAttributes.normal||[],R=o.morphAttributes.color||[],A=0;if(p===!0)A=1;if(y===!0)A=2;if(M===!0)A=3;let b=o.attributes.position.count*A,E=1;if(b>e.maxTextureSize)E=Math.ceil(b/e.maxTextureSize),b=e.maxTextureSize;let T=new Float32Array(b*E*4*d),P=new Pr(T,b,E,d);P.type=Gi,P.needsUpdate=!0;let x=A*4;for(let V=0;V<d;V++){let C=m[V],G=f[V],J=R[V],k=b*E*4*V;for(let q=0;q<C.count;q++){let W=q*x;if(p===!0)s.fromBufferAttribute(C,q),T[k+W+0]=s.x,T[k+W+1]=s.y,T[k+W+2]=s.z,T[k+W+3]=0;if(y===!0)s.fromBufferAttribute(G,q),T[k+W+4]=s.x,T[k+W+5]=s.y,T[k+W+6]=s.z,T[k+W+7]=0;if(M===!0)s.fromBufferAttribute(J,q),T[k+W+8]=s.x,T[k+W+9]=s.y,T[k+W+10]=s.z,T[k+W+11]=J.itemSize===4?s.w:1}}c={count:d,texture:P,size:new Ft(b,E)},n.set(o,c),o.addEventListener("dispose",S)}if(a.isInstancedMesh===!0&&a.morphTexture!==null)l.getUniforms().setValue(t,"morphTexture",a.morphTexture,i);else{let p=0;for(let M=0;M<h.length;M++)p+=h[M];let y=o.morphTargetsRelative?1:1-p;l.getUniforms().setValue(t,"morphTargetBaseInfluence",y),l.getUniforms().setValue(t,"morphTargetInfluences",h)}l.getUniforms().setValue(t,"morphTargetsTexture",c.texture,i),l.getUniforms().setValue(t,"morphTargetsTextureSize",c.size)}return{update:r}}function yg(t,e,i,n,s){let r=new WeakMap;function a(h){let u=s.render.frame,d=h.geometry,c=e.get(h,d);if(r.get(c)!==u)e.update(c),r.set(c,u);if(h.isInstancedMesh){if(h.hasEventListener("dispose",l)===!1)h.addEventListener("dispose",l);if(r.get(h)!==u){if(i.update(h.instanceMatrix,t.ARRAY_BUFFER),h.instanceColor!==null)i.update(h.instanceColor,t.ARRAY_BUFFER);r.set(h,u)}}if(h.isSkinnedMesh){let p=h.skeleton;if(r.get(p)!==u)p.update(),r.set(p,u)}return c}function o(){r=new WeakMap}function l(h){let u=h.target;if(u.removeEventListener("dispose",l),n.releaseStatesOfObject(u),i.remove(u.instanceMatrix),u.instanceColor!==null)i.remove(u.instanceColor)}return{update:a,dispose:o}}var vg={[ja]:"LINEAR_TONE_MAPPING",[Qa]:"REINHARD_TONE_MAPPING",[to]:"CINEON_TONE_MAPPING",[eo]:"ACES_FILMIC_TONE_MAPPING",[no]:"AGX_TONE_MAPPING",[so]:"NEUTRAL_TONE_MAPPING",[io]:"CUSTOM_TONE_MAPPING"};function bg(t,e,i,n,s,r){let a=new pi(e,i,{type:t,depthBuffer:s,stencilBuffer:r,samples:n?4:0,depthTexture:s?new an(e,i):void 0}),o=new pi(e,i,{type:Hi,depthBuffer:!1,stencilBuffer:!1}),l=new Qe;l.setAttribute("position",new ze([-1,3,0,-1,-1,0,3,-1,0],3)),l.setAttribute("uv",new ze([0,2,0,0,2,0],2));let h=new tl({uniforms:{tDiffuse:{value:null}},vertexShader:`
			precision highp float;

			uniform mat4 modelViewMatrix;
			uniform mat4 projectionMatrix;

			attribute vec3 position;
			attribute vec2 uv;

			varying vec2 vUv;

			void main() {
				vUv = uv;
				gl_Position = projectionMatrix * modelViewMatrix * vec4( position, 1.0 );
			}`,fragmentShader:`
			precision highp float;

			uniform sampler2D tDiffuse;

			varying vec2 vUv;

			#include <tonemapping_pars_fragment>
			#include <colorspace_pars_fragment>

			void main() {
				gl_FragColor = texture2D( tDiffuse, vUv );

				#ifdef LINEAR_TONE_MAPPING
					gl_FragColor.rgb = LinearToneMapping( gl_FragColor.rgb );
				#elif defined( REINHARD_TONE_MAPPING )
					gl_FragColor.rgb = ReinhardToneMapping( gl_FragColor.rgb );
				#elif defined( CINEON_TONE_MAPPING )
					gl_FragColor.rgb = CineonToneMapping( gl_FragColor.rgb );
				#elif defined( ACES_FILMIC_TONE_MAPPING )
					gl_FragColor.rgb = ACESFilmicToneMapping( gl_FragColor.rgb );
				#elif defined( AGX_TONE_MAPPING )
					gl_FragColor.rgb = AgXToneMapping( gl_FragColor.rgb );
				#elif defined( NEUTRAL_TONE_MAPPING )
					gl_FragColor.rgb = NeutralToneMapping( gl_FragColor.rgb );
				#elif defined( CUSTOM_TONE_MAPPING )
					gl_FragColor.rgb = CustomToneMapping( gl_FragColor.rgb );
				#endif

				#ifdef SRGB_TRANSFER
					gl_FragColor = sRGBTransferOETF( gl_FragColor );
				#endif
			}`,depthTest:!1,depthWrite:!1}),u=new Ae(l,h),d=new Yr(-1,1,1,-1,0,1),c=null,p=null,y=!1,M,m=null,f=[],R=!1;this.setSize=function(A,b){a.setSize(A,b),o.setSize(A,b);for(let E=0;E<f.length;E++){let T=f[E];if(T.setSize)T.setSize(A,b)}},this.setEffects=function(A){f=A,R=f.length>0&&f[0].isRenderPass===!0;let{width:b,height:E}=a;for(let T=0;T<f.length;T++){let P=f[T];if(P.setSize)P.setSize(b,E)}},this.begin=function(A,b){if(y)return!1;if(A.toneMapping===Si&&f.length===0)return!1;if(m=b,b!==null){let{width:E,height:T}=b;if(a.width!==E||a.height!==T)this.setSize(E,T)}if(R===!1)A.setRenderTarget(a);return M=A.toneMapping,A.toneMapping=Si,!0},this.hasRenderPass=function(){return R},this.end=function(A,b){A.toneMapping=M,y=!0;let E=a,T=o;for(let P=0;P<f.length;P++){let x=f[P];if(x.enabled===!1)continue;if(x.render(A,T,E,b),x.needsSwap!==!1){let S=E;E=T,T=S}}if(c!==A.outputColorSpace||p!==A.toneMapping){if(c=A.outputColorSpace,p=A.toneMapping,h.defines={},$t.getTransfer(c)===de)h.defines.SRGB_TRANSFER="";let P=vg[p];if(P)h.defines[P]="";h.needsUpdate=!0}h.uniforms.tDiffuse.value=E.texture,A.setRenderTarget(m),A.render(u,d),m=null,y=!1},this.isCompositing=function(){return y},this.dispose=function(){if(a.depthTexture)a.depthTexture.dispose();a.dispose(),o.dispose(),l.dispose(),h.dispose()}}var $u=new We,Tl=new an(1,1),Ju=new Pr,Ku=new Jo,ju=new kr,Pu=[],Iu=[],Lu=new Float32Array(16),Nu=new Float32Array(9),Du=new Float32Array(4);function rs(t,e,i){let n=t[0];if(n<=0||n>0)return t;let s=e*i,r=Pu[s];if(r===void 0)r=new Float32Array(s),Pu[s]=r;if(e!==0){n.toArray(r,0);for(let a=1,o=0;a!==e;++a)o+=i,t[a].toArray(r,o)}return r}function Le(t,e){if(t.length!==e.length)return!1;for(let i=0,n=t.length;i<n;i++)if(t[i]!==e[i])return!1;return!0}function Ne(t,e){for(let i=0,n=e.length;i<n;i++)t[i]=e[i]}function Kr(t,e){let i=Iu[e];if(i===void 0)i=new Int32Array(e),Iu[e]=i;for(let n=0;n!==e;++n)i[n]=t.allocateTextureUnit();return i}function Sg(t,e){let i=this.cache;if(i[0]===e)return;t.uniform1f(this.addr,e),i[0]=e}function Mg(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y)t.uniform2f(this.addr,e.x,e.y),i[0]=e.x,i[1]=e.y}else{if(Le(i,e))return;t.uniform2fv(this.addr,e),Ne(i,e)}}function wg(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y||i[2]!==e.z)t.uniform3f(this.addr,e.x,e.y,e.z),i[0]=e.x,i[1]=e.y,i[2]=e.z}else if(e.r!==void 0){if(i[0]!==e.r||i[1]!==e.g||i[2]!==e.b)t.uniform3f(this.addr,e.r,e.g,e.b),i[0]=e.r,i[1]=e.g,i[2]=e.b}else{if(Le(i,e))return;t.uniform3fv(this.addr,e),Ne(i,e)}}function Eg(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y||i[2]!==e.z||i[3]!==e.w)t.uniform4f(this.addr,e.x,e.y,e.z,e.w),i[0]=e.x,i[1]=e.y,i[2]=e.z,i[3]=e.w}else{if(Le(i,e))return;t.uniform4fv(this.addr,e),Ne(i,e)}}function Tg(t,e){let i=this.cache,n=e.elements;if(n===void 0){if(Le(i,e))return;t.uniformMatrix2fv(this.addr,!1,e),Ne(i,e)}else{if(Le(i,n))return;Du.set(n),t.uniformMatrix2fv(this.addr,!1,Du),Ne(i,n)}}function Ag(t,e){let i=this.cache,n=e.elements;if(n===void 0){if(Le(i,e))return;t.uniformMatrix3fv(this.addr,!1,e),Ne(i,e)}else{if(Le(i,n))return;Nu.set(n),t.uniformMatrix3fv(this.addr,!1,Nu),Ne(i,n)}}function Rg(t,e){let i=this.cache,n=e.elements;if(n===void 0){if(Le(i,e))return;t.uniformMatrix4fv(this.addr,!1,e),Ne(i,e)}else{if(Le(i,n))return;Lu.set(n),t.uniformMatrix4fv(this.addr,!1,Lu),Ne(i,n)}}function Cg(t,e){let i=this.cache;if(i[0]===e)return;t.uniform1i(this.addr,e),i[0]=e}function Pg(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y)t.uniform2i(this.addr,e.x,e.y),i[0]=e.x,i[1]=e.y}else{if(Le(i,e))return;t.uniform2iv(this.addr,e),Ne(i,e)}}function Ig(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y||i[2]!==e.z)t.uniform3i(this.addr,e.x,e.y,e.z),i[0]=e.x,i[1]=e.y,i[2]=e.z}else{if(Le(i,e))return;t.uniform3iv(this.addr,e),Ne(i,e)}}function Lg(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y||i[2]!==e.z||i[3]!==e.w)t.uniform4i(this.addr,e.x,e.y,e.z,e.w),i[0]=e.x,i[1]=e.y,i[2]=e.z,i[3]=e.w}else{if(Le(i,e))return;t.uniform4iv(this.addr,e),Ne(i,e)}}function Ng(t,e){let i=this.cache;if(i[0]===e)return;t.uniform1ui(this.addr,e),i[0]=e}function Dg(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y)t.uniform2ui(this.addr,e.x,e.y),i[0]=e.x,i[1]=e.y}else{if(Le(i,e))return;t.uniform2uiv(this.addr,e),Ne(i,e)}}function Ug(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y||i[2]!==e.z)t.uniform3ui(this.addr,e.x,e.y,e.z),i[0]=e.x,i[1]=e.y,i[2]=e.z}else{if(Le(i,e))return;t.uniform3uiv(this.addr,e),Ne(i,e)}}function Fg(t,e){let i=this.cache;if(e.x!==void 0){if(i[0]!==e.x||i[1]!==e.y||i[2]!==e.z||i[3]!==e.w)t.uniform4ui(this.addr,e.x,e.y,e.z,e.w),i[0]=e.x,i[1]=e.y,i[2]=e.z,i[3]=e.w}else{if(Le(i,e))return;t.uniform4uiv(this.addr,e),Ne(i,e)}}function Og(t,e,i){let n=this.cache,s=i.allocateTextureUnit();if(n[0]!==s)t.uniform1i(this.addr,s),n[0]=s;let r;if(this.type===t.SAMPLER_2D_SHADOW)Tl.compareFunction=i.isReversedDepthBuffer()?Cr:Rr,r=Tl;else r=$u;i.setTexture2D(e||r,s)}function Bg(t,e,i){let n=this.cache,s=i.allocateTextureUnit();if(n[0]!==s)t.uniform1i(this.addr,s),n[0]=s;i.setTexture3D(e||Ku,s)}function zg(t,e,i){let n=this.cache,s=i.allocateTextureUnit();if(n[0]!==s)t.uniform1i(this.addr,s),n[0]=s;i.setTextureCube(e||ju,s)}function kg(t,e,i){let n=this.cache,s=i.allocateTextureUnit();if(n[0]!==s)t.uniform1i(this.addr,s),n[0]=s;i.setTexture2DArray(e||Ju,s)}function Gg(t){switch(t){case 5126:return Sg;case 35664:return Mg;case 35665:return wg;case 35666:return Eg;case 35674:return Tg;case 35675:return Ag;case 35676:return Rg;case 5124:case 35670:return Cg;case 35667:case 35671:return Pg;case 35668:case 35672:return Ig;case 35669:case 35673:return Lg;case 5125:return Ng;case 36294:return Dg;case 36295:return Ug;case 36296:return Fg;case 35678:case 36198:case 36298:case 36306:case 35682:return Og;case 35679:case 36299:case 36307:return Bg;case 35680:case 36300:case 36308:case 36293:return zg;case 36289:case 36303:case 36311:case 36292:return kg}}function Hg(t,e){t.uniform1fv(this.addr,e)}function Vg(t,e){let i=rs(e,this.size,2);t.uniform2fv(this.addr,i)}function Wg(t,e){let i=rs(e,this.size,3);t.uniform3fv(this.addr,i)}function Xg(t,e){let i=rs(e,this.size,4);t.uniform4fv(this.addr,i)}function qg(t,e){let i=rs(e,this.size,4);t.uniformMatrix2fv(this.addr,!1,i)}function Yg(t,e){let i=rs(e,this.size,9);t.uniformMatrix3fv(this.addr,!1,i)}function Zg(t,e){let i=rs(e,this.size,16);t.uniformMatrix4fv(this.addr,!1,i)}function $g(t,e){t.uniform1iv(this.addr,e)}function Jg(t,e){t.uniform2iv(this.addr,e)}function Kg(t,e){t.uniform3iv(this.addr,e)}function jg(t,e){t.uniform4iv(this.addr,e)}function Qg(t,e){t.uniform1uiv(this.addr,e)}function tx(t,e){t.uniform2uiv(this.addr,e)}function ex(t,e){t.uniform3uiv(this.addr,e)}function ix(t,e){t.uniform4uiv(this.addr,e)}function nx(t,e,i){let n=this.cache,s=e.length,r=Kr(i,s);if(!Le(n,r))t.uniform1iv(this.addr,r),Ne(n,r);let a;if(this.type===t.SAMPLER_2D_SHADOW)a=Tl;else a=$u;for(let o=0;o!==s;++o)i.setTexture2D(e[o]||a,r[o])}function sx(t,e,i){let n=this.cache,s=e.length,r=Kr(i,s);if(!Le(n,r))t.uniform1iv(this.addr,r),Ne(n,r);for(let a=0;a!==s;++a)i.setTexture3D(e[a]||Ku,r[a])}function rx(t,e,i){let n=this.cache,s=e.length,r=Kr(i,s);if(!Le(n,r))t.uniform1iv(this.addr,r),Ne(n,r);for(let a=0;a!==s;++a)i.setTextureCube(e[a]||ju,r[a])}function ax(t,e,i){let n=this.cache,s=e.length,r=Kr(i,s);if(!Le(n,r))t.uniform1iv(this.addr,r),Ne(n,r);for(let a=0;a!==s;++a)i.setTexture2DArray(e[a]||Ju,r[a])}function ox(t){switch(t){case 5126:return Hg;case 35664:return Vg;case 35665:return Wg;case 35666:return Xg;case 35674:return qg;case 35675:return Yg;case 35676:return Zg;case 5124:case 35670:return $g;case 35667:case 35671:return Jg;case 35668:case 35672:return Kg;case 35669:case 35673:return jg;case 5125:return Qg;case 36294:return tx;case 36295:return ex;case 36296:return ix;case 35678:case 36198:case 36298:case 36306:case 35682:return nx;case 35679:case 36299:case 36307:return sx;case 35680:case 36300:case 36308:case 36293:return rx;case 36289:case 36303:case 36311:case 36292:return ax}}class Qu{constructor(t,e,i){this.id=t,this.addr=i,this.cache=[],this.type=e.type,this.setValue=Gg(e.type)}}class td{constructor(t,e,i){this.id=t,this.addr=i,this.cache=[],this.type=e.type,this.size=e.size,this.setValue=ox(e.type)}}class ed{constructor(t){this.id=t,this.seq=[],this.map={}}setValue(t,e,i){let n=this.seq;for(let s=0,r=n.length;s!==r;++s){let a=n[s];a.setValue(t,e[a.id],i)}}}var Ml=/(\w+)(\])?(\[|\.)?/g;function Uu(t,e){t.seq.push(e),t.map[e.id]=e}function lx(t,e,i){let n=t.name,s=n.length;Ml.lastIndex=0;while(!0){let r=Ml.exec(n),a=Ml.lastIndex,o=r[1],l=r[2]==="]",h=r[3];if(l)o=o|0;if(h===void 0||h==="["&&a+2===s){Uu(i,h===void 0?new Qu(o,t,e):new td(o,t,e));break}else{let d=i.map[o];if(d===void 0)d=new ed(o),Uu(i,d);i=d}}}class Fs{constructor(t,e){this.seq=[],this.map={};let i=t.getProgramParameter(e,t.ACTIVE_UNIFORMS);for(let r=0;r<i;++r){let a=t.getActiveUniform(e,r),o=t.getUniformLocation(e,a.name);lx(a,o,this)}let n=[],s=[];for(let r of this.seq)if(r.type===t.SAMPLER_2D_SHADOW||r.type===t.SAMPLER_CUBE_SHADOW||r.type===t.SAMPLER_2D_ARRAY_SHADOW)n.push(r);else s.push(r);if(n.length>0)this.seq=n.concat(s)}setValue(t,e,i,n){let s=this.map[e];if(s!==void 0)s.setValue(t,i,n)}setOptional(t,e,i){let n=e[i];if(n!==void 0)this.setValue(t,i,n)}static upload(t,e,i,n){for(let s=0,r=e.length;s!==r;++s){let a=e[s],o=i[a.id];if(o.needsUpdate!==!1)a.setValue(t,o.value,n)}}static seqWithValue(t,e){let i=[];for(let n=0,s=t.length;n!==s;++n){let r=t[n];if(r.id in e)i.push(r)}return i}}function Fu(t,e,i){let n=t.createShader(e);return t.shaderSource(n,i),t.compileShader(n),n}var hx=37297,cx=0;function ux(t,e){let i=t.split(`
`),n=[],s=Math.max(e-6,0),r=Math.min(e+6,i.length);for(let a=s;a<r;a++){let o=a+1;n.push(`${o===e?">":" "} ${o}: ${i[a]}`)}return n.join(`
`)}var Ou=new Ot;function dx(t){$t._getMatrix(Ou,$t.workingColorSpace,t);let e=`mat3( ${Ou.elements.map((i)=>i.toFixed(4))} )`;switch($t.getTransfer(t)){case Wo:return[e,"LinearTransferOETF"];case de:return[e,"sRGBTransferOETF"];default:return Pt("WebGLProgram: Unsupported color space: ",t),[e,"LinearTransferOETF"]}}function Bu(t,e,i){let n=t.getShaderParameter(e,t.COMPILE_STATUS),r=(t.getShaderInfoLog(e)||"").trim();if(n&&r==="")return"";let a=/ERROR: 0:(\d+)/.exec(r);if(a){let o=parseInt(a[1]);return i.toUpperCase()+`

`+r+`

`+ux(t.getShaderSource(e),o)}else return r}function fx(t,e){let i=dx(e);return[`vec4 ${t}( vec4 value ) {`,`	return ${i[1]}( vec4( value.rgb * ${i[0]}, value.a ) );`,"}"].join(`
`)}var px={[ja]:"Linear",[Qa]:"Reinhard",[to]:"Cineon",[eo]:"ACESFilmic",[no]:"AgX",[so]:"Neutral",[io]:"Custom"};function mx(t,e){let i=px[e];if(i===void 0)return Pt("WebGLProgram: Unsupported toneMapping:",e),"vec3 "+t+"( vec3 color ) { return LinearToneMapping( color ); }";return"vec3 "+t+"( vec3 color ) { return "+i+"ToneMapping( color ); }"}var $r=new w;function gx(){$t.getLuminanceCoefficients($r);let t=$r.x.toFixed(4),e=$r.y.toFixed(4),i=$r.z.toFixed(4);return["float luminance( const in vec3 rgb ) {",`	const vec3 weights = vec3( ${t}, ${e}, ${i} );`,"\treturn dot( weights, rgb );","}"].join(`
`)}function xx(t){return[t.extensionClipCullDistance?"#extension GL_ANGLE_clip_cull_distance : require":"",t.extensionMultiDraw?"#extension GL_ANGLE_multi_draw : require":""].filter(Us).join(`
`)}function _x(t){let e=[];for(let i in t){let n=t[i];if(n===!1)continue;e.push("#define "+i+" "+n)}return e.join(`
`)}function yx(t,e){let i={},n=t.getProgramParameter(e,t.ACTIVE_ATTRIBUTES);for(let s=0;s<n;s++){let r=t.getActiveAttrib(e,s),a=r.name,o=1;if(r.type===t.FLOAT_MAT2)o=2;if(r.type===t.FLOAT_MAT3)o=3;if(r.type===t.FLOAT_MAT4)o=4;i[a]={type:r.type,location:t.getAttribLocation(e,a),locationSize:o}}return i}function Us(t){return t!==""}function zu(t,e){let i=e.numSpotLightShadows+e.numSpotLightMaps-e.numSpotLightShadowsWithMaps;return t.replace(/NUM_DIR_LIGHTS/g,e.numDirLights).replace(/NUM_SPOT_LIGHTS/g,e.numSpotLights).replace(/NUM_SPOT_LIGHT_MAPS/g,e.numSpotLightMaps).replace(/NUM_SPOT_LIGHT_COORDS/g,i).replace(/NUM_RECT_AREA_LIGHTS/g,e.numRectAreaLights).replace(/NUM_POINT_LIGHTS/g,e.numPointLights).replace(/NUM_HEMI_LIGHTS/g,e.numHemiLights).replace(/NUM_DIR_LIGHT_SHADOWS/g,e.numDirLightShadows).replace(/NUM_SPOT_LIGHT_SHADOWS_WITH_MAPS/g,e.numSpotLightShadowsWithMaps).replace(/NUM_SPOT_LIGHT_SHADOWS/g,e.numSpotLightShadows).replace(/NUM_POINT_LIGHT_SHADOWS/g,e.numPointLightShadows)}function ku(t,e){return t.replace(/NUM_CLIPPING_PLANES/g,e.numClippingPlanes).replace(/UNION_CLIPPING_PLANES/g,e.numClippingPlanes-e.numClipIntersection)}var vx=/^[ \t]*#include +<([\w\d./]+)>/gm;function Al(t){return t.replace(vx,Sx)}var bx=new Map;function Sx(t,e){let i=Vt[e];if(i===void 0){let n=bx.get(e);if(n!==void 0)i=Vt[n],Pt('WebGLRenderer: Shader chunk "%s" has been deprecated. Use "%s" instead.',e,n);else throw Error("THREE.WebGLProgram: Can not resolve #include <"+e+">")}return Al(i)}var Mx=/#pragma unroll_loop_start\s+for\s*\(\s*int\s+i\s*=\s*(\d+)\s*;\s*i\s*<\s*(\d+)\s*;\s*i\s*\+\+\s*\)\s*{([\s\S]+?)}\s+#pragma unroll_loop_end/g;function Gu(t){return t.replace(Mx,wx)}function wx(t,e,i,n){let s="";for(let r=parseInt(e);r<parseInt(i);r++)s+=n.replace(/\[\s*i\s*\]/g,"[ "+r+" ]").replace(/UNROLLED_LOOP_INDEX/g,r);return s}function Hu(t){let e=`precision ${t.precision} float;
	precision ${t.precision} int;
	precision ${t.precision} sampler2D;
	precision ${t.precision} samplerCube;
	precision ${t.precision} sampler3D;
	precision ${t.precision} sampler2DArray;
	precision ${t.precision} sampler2DShadow;
	precision ${t.precision} samplerCubeShadow;
	precision ${t.precision} sampler2DArrayShadow;
	precision ${t.precision} isampler2D;
	precision ${t.precision} isampler3D;
	precision ${t.precision} isamplerCube;
	precision ${t.precision} isampler2DArray;
	precision ${t.precision} usampler2D;
	precision ${t.precision} usampler3D;
	precision ${t.precision} usamplerCube;
	precision ${t.precision} usampler2DArray;
	`;if(t.precision==="highp")e+=`
#define HIGH_PRECISION`;else if(t.precision==="mediump")e+=`
#define MEDIUM_PRECISION`;else if(t.precision==="lowp")e+=`
#define LOW_PRECISION`;return e}var Ex={[Ms]:"SHADOWMAP_TYPE_PCF",[Jn]:"SHADOWMAP_TYPE_VSM"};function Tx(t){return Ex[t.shadowMapType]||"SHADOWMAP_TYPE_BASIC"}var Ax={[Qn]:"ENVMAP_TYPE_CUBE",[vn]:"ENVMAP_TYPE_CUBE",[Es]:"ENVMAP_TYPE_CUBE_UV"};function Rx(t){if(t.envMap===!1)return"ENVMAP_TYPE_CUBE";return Ax[t.envMapMode]||"ENVMAP_TYPE_CUBE"}var Cx={[vn]:"ENVMAP_MODE_REFRACTION"};function Px(t){if(t.envMap===!1)return"ENVMAP_MODE_REFLECTION";return Cx[t.envMapMode]||"ENVMAP_MODE_REFLECTION"}var Ix={[Jc]:"ENVMAP_BLENDING_MULTIPLY",[Kc]:"ENVMAP_BLENDING_MIX",[jc]:"ENVMAP_BLENDING_ADD"};function Lx(t){if(t.envMap===!1)return"ENVMAP_BLENDING_NONE";return Ix[t.combine]||"ENVMAP_BLENDING_NONE"}function Nx(t){let e=t.envMapCubeUVHeight;if(e===null)return null;let i=Math.log2(e)-2,n=1/e;return{texelWidth:1/(3*Math.max(Math.pow(2,i),112)),texelHeight:n,maxMip:i}}function Dx(t,e,i,n){let s=t.getContext(),{defines:r,vertexShader:a,fragmentShader:o}=i,l=Tx(i),h=Rx(i),u=Px(i),d=Lx(i),c=Nx(i),p=xx(i),y=_x(r),M=s.createProgram(),m,f,R=i.glslVersion?"#version "+i.glslVersion+`
`:"";if(i.isRawShaderMaterial){if(m=["#define SHADER_TYPE "+i.shaderType,"#define SHADER_NAME "+i.shaderName,y].filter(Us).join(`
`),m.length>0)m+=`
`;if(f=["#define SHADER_TYPE "+i.shaderType,"#define SHADER_NAME "+i.shaderName,y].filter(Us).join(`
`),f.length>0)f+=`
`}else m=[Hu(i),"#define SHADER_TYPE "+i.shaderType,"#define SHADER_NAME "+i.shaderName,y,i.extensionClipCullDistance?"#define USE_CLIP_DISTANCE":"",i.batching?"#define USE_BATCHING":"",i.batchingColor?"#define USE_BATCHING_COLOR":"",i.instancing?"#define USE_INSTANCING":"",i.instancingColor?"#define USE_INSTANCING_COLOR":"",i.instancingMorph?"#define USE_INSTANCING_MORPH":"",i.useFog&&i.fog?"#define USE_FOG":"",i.useFog&&i.fogExp2?"#define FOG_EXP2":"",i.map?"#define USE_MAP":"",i.envMap?"#define USE_ENVMAP":"",i.envMap?"#define "+u:"",i.lightMap?"#define USE_LIGHTMAP":"",i.aoMap?"#define USE_AOMAP":"",i.bumpMap?"#define USE_BUMPMAP":"",i.normalMap?"#define USE_NORMALMAP":"",i.normalMapObjectSpace?"#define USE_NORMALMAP_OBJECTSPACE":"",i.normalMapTangentSpace?"#define USE_NORMALMAP_TANGENTSPACE":"",i.displacementMap?"#define USE_DISPLACEMENTMAP":"",i.emissiveMap?"#define USE_EMISSIVEMAP":"",i.anisotropy?"#define USE_ANISOTROPY":"",i.anisotropyMap?"#define USE_ANISOTROPYMAP":"",i.clearcoatMap?"#define USE_CLEARCOATMAP":"",i.clearcoatRoughnessMap?"#define USE_CLEARCOAT_ROUGHNESSMAP":"",i.clearcoatNormalMap?"#define USE_CLEARCOAT_NORMALMAP":"",i.iridescenceMap?"#define USE_IRIDESCENCEMAP":"",i.iridescenceThicknessMap?"#define USE_IRIDESCENCE_THICKNESSMAP":"",i.specularMap?"#define USE_SPECULARMAP":"",i.specularColorMap?"#define USE_SPECULAR_COLORMAP":"",i.specularIntensityMap?"#define USE_SPECULAR_INTENSITYMAP":"",i.roughnessMap?"#define USE_ROUGHNESSMAP":"",i.metalnessMap?"#define USE_METALNESSMAP":"",i.alphaMap?"#define USE_ALPHAMAP":"",i.alphaHash?"#define USE_ALPHAHASH":"",i.transmission?"#define USE_TRANSMISSION":"",i.transmissionMap?"#define USE_TRANSMISSIONMAP":"",i.thicknessMap?"#define USE_THICKNESSMAP":"",i.sheenColorMap?"#define USE_SHEEN_COLORMAP":"",i.sheenRoughnessMap?"#define USE_SHEEN_ROUGHNESSMAP":"",i.mapUv?"#define MAP_UV "+i.mapUv:"",i.alphaMapUv?"#define ALPHAMAP_UV "+i.alphaMapUv:"",i.lightMapUv?"#define LIGHTMAP_UV "+i.lightMapUv:"",i.aoMapUv?"#define AOMAP_UV "+i.aoMapUv:"",i.emissiveMapUv?"#define EMISSIVEMAP_UV "+i.emissiveMapUv:"",i.bumpMapUv?"#define BUMPMAP_UV "+i.bumpMapUv:"",i.normalMapUv?"#define NORMALMAP_UV "+i.normalMapUv:"",i.displacementMapUv?"#define DISPLACEMENTMAP_UV "+i.displacementMapUv:"",i.metalnessMapUv?"#define METALNESSMAP_UV "+i.metalnessMapUv:"",i.roughnessMapUv?"#define ROUGHNESSMAP_UV "+i.roughnessMapUv:"",i.anisotropyMapUv?"#define ANISOTROPYMAP_UV "+i.anisotropyMapUv:"",i.clearcoatMapUv?"#define CLEARCOATMAP_UV "+i.clearcoatMapUv:"",i.clearcoatNormalMapUv?"#define CLEARCOAT_NORMALMAP_UV "+i.clearcoatNormalMapUv:"",i.clearcoatRoughnessMapUv?"#define CLEARCOAT_ROUGHNESSMAP_UV "+i.clearcoatRoughnessMapUv:"",i.iridescenceMapUv?"#define IRIDESCENCEMAP_UV "+i.iridescenceMapUv:"",i.iridescenceThicknessMapUv?"#define IRIDESCENCE_THICKNESSMAP_UV "+i.iridescenceThicknessMapUv:"",i.sheenColorMapUv?"#define SHEEN_COLORMAP_UV "+i.sheenColorMapUv:"",i.sheenRoughnessMapUv?"#define SHEEN_ROUGHNESSMAP_UV "+i.sheenRoughnessMapUv:"",i.specularMapUv?"#define SPECULARMAP_UV "+i.specularMapUv:"",i.specularColorMapUv?"#define SPECULAR_COLORMAP_UV "+i.specularColorMapUv:"",i.specularIntensityMapUv?"#define SPECULAR_INTENSITYMAP_UV "+i.specularIntensityMapUv:"",i.transmissionMapUv?"#define TRANSMISSIONMAP_UV "+i.transmissionMapUv:"",i.thicknessMapUv?"#define THICKNESSMAP_UV "+i.thicknessMapUv:"",i.vertexTangents&&i.flatShading===!1?"#define USE_TANGENT":"",i.vertexNormals?"#define HAS_NORMAL":"",i.vertexColors?"#define USE_COLOR":"",i.vertexAlphas?"#define USE_COLOR_ALPHA":"",i.vertexUv1s?"#define USE_UV1":"",i.vertexUv2s?"#define USE_UV2":"",i.vertexUv3s?"#define USE_UV3":"",i.pointsUvs?"#define USE_POINTS_UV":"",i.flatShading?"#define FLAT_SHADED":"",i.skinning?"#define USE_SKINNING":"",i.morphTargets?"#define USE_MORPHTARGETS":"",i.morphNormals&&i.flatShading===!1?"#define USE_MORPHNORMALS":"",i.morphColors?"#define USE_MORPHCOLORS":"",i.morphTargetsCount>0?"#define MORPHTARGETS_TEXTURE_STRIDE "+i.morphTextureStride:"",i.morphTargetsCount>0?"#define MORPHTARGETS_COUNT "+i.morphTargetsCount:"",i.doubleSided?"#define DOUBLE_SIDED":"",i.flipSided?"#define FLIP_SIDED":"",i.shadowMapEnabled?"#define USE_SHADOWMAP":"",i.shadowMapEnabled?"#define "+l:"",i.sizeAttenuation?"#define USE_SIZEATTENUATION":"",i.numLightProbes>0?"#define USE_LIGHT_PROBES":"",i.logarithmicDepthBuffer?"#define USE_LOGARITHMIC_DEPTH_BUFFER":"",i.reversedDepthBuffer?"#define USE_REVERSED_DEPTH_BUFFER":"","uniform mat4 modelMatrix;","uniform mat4 modelViewMatrix;","uniform mat4 projectionMatrix;","uniform mat4 viewMatrix;","uniform mat3 normalMatrix;","uniform vec3 cameraPosition;","uniform bool isOrthographic;","#ifdef USE_INSTANCING","\tattribute mat4 instanceMatrix;","#endif","#ifdef USE_INSTANCING_COLOR","\tattribute vec3 instanceColor;","#endif","#ifdef USE_INSTANCING_MORPH","\tuniform sampler2D morphTexture;","#endif","attribute vec3 position;","attribute vec3 normal;","attribute vec2 uv;","#ifdef USE_UV1","\tattribute vec2 uv1;","#endif","#ifdef USE_UV2","\tattribute vec2 uv2;","#endif","#ifdef USE_UV3","\tattribute vec2 uv3;","#endif","#ifdef USE_TANGENT","\tattribute vec4 tangent;","#endif","#if defined( USE_COLOR_ALPHA )","\tattribute vec4 color;","#elif defined( USE_COLOR )","\tattribute vec3 color;","#endif","#ifdef USE_SKINNING","\tattribute vec4 skinIndex;","\tattribute vec4 skinWeight;","#endif",`
`].filter(Us).join(`
`),f=[Hu(i),"#define SHADER_TYPE "+i.shaderType,"#define SHADER_NAME "+i.shaderName,y,i.useFog&&i.fog?"#define USE_FOG":"",i.useFog&&i.fogExp2?"#define FOG_EXP2":"",i.alphaToCoverage?"#define ALPHA_TO_COVERAGE":"",i.map?"#define USE_MAP":"",i.matcap?"#define USE_MATCAP":"",i.envMap?"#define USE_ENVMAP":"",i.envMap?"#define "+h:"",i.envMap?"#define "+u:"",i.envMap?"#define "+d:"",c?"#define CUBEUV_TEXEL_WIDTH "+c.texelWidth:"",c?"#define CUBEUV_TEXEL_HEIGHT "+c.texelHeight:"",c?"#define CUBEUV_MAX_MIP "+c.maxMip+".0":"",i.lightMap?"#define USE_LIGHTMAP":"",i.aoMap?"#define USE_AOMAP":"",i.bumpMap?"#define USE_BUMPMAP":"",i.normalMap?"#define USE_NORMALMAP":"",i.normalMapObjectSpace?"#define USE_NORMALMAP_OBJECTSPACE":"",i.normalMapTangentSpace?"#define USE_NORMALMAP_TANGENTSPACE":"",i.packedNormalMap?"#define USE_PACKED_NORMALMAP":"",i.emissiveMap?"#define USE_EMISSIVEMAP":"",i.anisotropy?"#define USE_ANISOTROPY":"",i.anisotropyMap?"#define USE_ANISOTROPYMAP":"",i.clearcoat?"#define USE_CLEARCOAT":"",i.clearcoatMap?"#define USE_CLEARCOATMAP":"",i.clearcoatRoughnessMap?"#define USE_CLEARCOAT_ROUGHNESSMAP":"",i.clearcoatNormalMap?"#define USE_CLEARCOAT_NORMALMAP":"",i.dispersion?"#define USE_DISPERSION":"",i.iridescence?"#define USE_IRIDESCENCE":"",i.iridescenceMap?"#define USE_IRIDESCENCEMAP":"",i.iridescenceThicknessMap?"#define USE_IRIDESCENCE_THICKNESSMAP":"",i.specularMap?"#define USE_SPECULARMAP":"",i.specularColorMap?"#define USE_SPECULAR_COLORMAP":"",i.specularIntensityMap?"#define USE_SPECULAR_INTENSITYMAP":"",i.roughnessMap?"#define USE_ROUGHNESSMAP":"",i.metalnessMap?"#define USE_METALNESSMAP":"",i.alphaMap?"#define USE_ALPHAMAP":"",i.alphaTest?"#define USE_ALPHATEST":"",i.alphaHash?"#define USE_ALPHAHASH":"",i.sheen?"#define USE_SHEEN":"",i.sheenColorMap?"#define USE_SHEEN_COLORMAP":"",i.sheenRoughnessMap?"#define USE_SHEEN_ROUGHNESSMAP":"",i.transmission?"#define USE_TRANSMISSION":"",i.transmissionMap?"#define USE_TRANSMISSIONMAP":"",i.thicknessMap?"#define USE_THICKNESSMAP":"",i.vertexTangents&&i.flatShading===!1?"#define USE_TANGENT":"",i.vertexColors||i.instancingColor?"#define USE_COLOR":"",i.vertexAlphas||i.batchingColor?"#define USE_COLOR_ALPHA":"",i.vertexUv1s?"#define USE_UV1":"",i.vertexUv2s?"#define USE_UV2":"",i.vertexUv3s?"#define USE_UV3":"",i.pointsUvs?"#define USE_POINTS_UV":"",i.gradientMap?"#define USE_GRADIENTMAP":"",i.flatShading?"#define FLAT_SHADED":"",i.doubleSided?"#define DOUBLE_SIDED":"",i.flipSided?"#define FLIP_SIDED":"",i.shadowMapEnabled?"#define USE_SHADOWMAP":"",i.shadowMapEnabled?"#define "+l:"",i.premultipliedAlpha?"#define PREMULTIPLIED_ALPHA":"",i.numLightProbes>0?"#define USE_LIGHT_PROBES":"",i.numLightProbeGrids>0?"#define USE_LIGHT_PROBES_GRID":"",i.decodeVideoTexture?"#define DECODE_VIDEO_TEXTURE":"",i.decodeVideoTextureEmissive?"#define DECODE_VIDEO_TEXTURE_EMISSIVE":"",i.logarithmicDepthBuffer?"#define USE_LOGARITHMIC_DEPTH_BUFFER":"",i.reversedDepthBuffer?"#define USE_REVERSED_DEPTH_BUFFER":"","uniform mat4 viewMatrix;","uniform vec3 cameraPosition;","uniform bool isOrthographic;",i.toneMapping!==Si?"#define TONE_MAPPING":"",i.toneMapping!==Si?Vt.tonemapping_pars_fragment:"",i.toneMapping!==Si?mx("toneMapping",i.toneMapping):"",i.dithering?"#define DITHERING":"",i.opaque?"#define OPAQUE":"",Vt.colorspace_pars_fragment,fx("linearToOutputTexel",i.outputColorSpace),gx(),i.useDepthPacking?"#define DEPTH_PACKING "+i.depthPacking:"",`
`].filter(Us).join(`
`);if(a=Al(a),a=zu(a,i),a=ku(a,i),o=Al(o),o=zu(o,i),o=ku(o,i),a=Gu(a),o=Gu(o),i.isRawShaderMaterial!==!0)R=`#version 300 es
`,m=[p,"#define attribute in","#define varying out","#define texture2D texture"].join(`
`)+`
`+m,f=["#define varying in",i.glslVersion===Xo?"":"layout(location = 0) out highp vec4 pc_fragColor;",i.glslVersion===Xo?"":"#define gl_FragColor pc_fragColor","#define gl_FragDepthEXT gl_FragDepth","#define texture2D texture","#define textureCube texture","#define texture2DProj textureProj","#define texture2DLodEXT textureLod","#define texture2DProjLodEXT textureProjLod","#define textureCubeLodEXT textureLod","#define texture2DGradEXT textureGrad","#define texture2DProjGradEXT textureProjGrad","#define textureCubeGradEXT textureGrad"].join(`
`)+`
`+f;let A=R+m+a,b=R+f+o,E=Fu(s,s.VERTEX_SHADER,A),T=Fu(s,s.FRAGMENT_SHADER,b);if(s.attachShader(M,E),s.attachShader(M,T),i.index0AttributeName!==void 0)s.bindAttribLocation(M,0,i.index0AttributeName);else if(i.hasPositionAttribute===!0)s.bindAttribLocation(M,0,"position");s.linkProgram(M);function P(C){if(t.debug.checkShaderErrors){let G=s.getProgramInfoLog(M)||"",J=s.getShaderInfoLog(E)||"",k=s.getShaderInfoLog(T)||"",q=G.trim(),W=J.trim(),O=k.trim(),Q=!0,et=!0;if(s.getProgramParameter(M,s.LINK_STATUS)===!1)if(Q=!1,typeof t.debug.onShaderError==="function")t.debug.onShaderError(s,M,E,T);else{let lt=Bu(s,E,"vertex"),wt=Bu(s,T,"fragment");Dt("WebGLProgram: Shader Error "+s.getError()+" - VALIDATE_STATUS "+s.getProgramParameter(M,s.VALIDATE_STATUS)+`

Material Name: `+C.name+`
Material Type: `+C.type+`

Program Info Log: `+q+`
`+lt+`
`+wt)}else if(q!=="")Pt("WebGLProgram: Program Info Log:",q);else if(W===""||O==="")et=!1;if(et)C.diagnostics={runnable:Q,programLog:q,vertexShader:{log:W,prefix:m},fragmentShader:{log:O,prefix:f}}}s.deleteShader(E),s.deleteShader(T),x=new Fs(s,M),S=yx(s,M)}let x;this.getUniforms=function(){if(x===void 0)P(this);return x};let S;this.getAttributes=function(){if(S===void 0)P(this);return S};let V=i.rendererExtensionParallelShaderCompile===!1;return this.isReady=function(){if(V===!1)V=s.getProgramParameter(M,hx);return V},this.destroy=function(){n.releaseStatesOfProgram(this),s.deleteProgram(M),this.program=void 0},this.type=i.shaderType,this.name=i.shaderName,this.id=cx++,this.cacheKey=e,this.usedTimes=1,this.program=M,this.vertexShader=E,this.fragmentShader=T,this}var Ux=0;class id{constructor(){this.shaderCache=new Map,this.materialCache=new Map}update(t,e,i){let n=this._getShaderCacheForMaterial(t);if(n.has(e)===!1)n.add(e),e.usedTimes++;if(n.has(i)===!1)n.add(i),i.usedTimes++;return this}remove(t){let e=this.materialCache.get(t);for(let i of e)if(i.usedTimes--,i.usedTimes===0)this.shaderCache.delete(i.code);return this.materialCache.delete(t),this}getVertexShaderStage(t){return this._getShaderStage(t.vertexShader)}getFragmentShaderStage(t){return this._getShaderStage(t.fragmentShader)}dispose(){this.shaderCache.clear(),this.materialCache.clear()}_getShaderCacheForMaterial(t){let e=this.materialCache,i=e.get(t);if(i===void 0)i=new Set,e.set(t,i);return i}_getShaderStage(t){let e=this.shaderCache,i=e.get(t);if(i===void 0)i=new nd(t),e.set(t,i);return i}}class nd{constructor(t){this.id=Ux++,this.code=t,this.usedTimes=0}}function Fx(t){return t===wn||t===Tr||t===Ar}function Ox(t,e,i,n,s,r){let a=new Ir,o=new id,l=new Set,h=[],u=new Map,{logarithmicDepthBuffer:d,precision:c}=n,p={MeshDepthMaterial:"depth",MeshDistanceMaterial:"distance",MeshNormalMaterial:"normal",MeshBasicMaterial:"basic",MeshLambertMaterial:"lambert",MeshPhongMaterial:"phong",MeshToonMaterial:"toon",MeshStandardMaterial:"physical",MeshPhysicalMaterial:"physical",MeshMatcapMaterial:"matcap",LineBasicMaterial:"basic",LineDashedMaterial:"dashed",PointsMaterial:"points",ShadowMaterial:"shadow",SpriteMaterial:"sprite"};function y(x){if(l.add(x),x===0)return"uv";return`uv${x}`}function M(x,S,V,C,G,J){let k=C.fog,q=G.geometry,W=x.isMeshStandardMaterial||x.isMeshLambertMaterial||x.isMeshPhongMaterial?C.environment:null,O=x.isMeshStandardMaterial||x.isMeshLambertMaterial&&!x.envMap||x.isMeshPhongMaterial&&!x.envMap,Q=e.get(x.envMap||W,O),et=!!Q&&Q.mapping===Es?Q.image.height:null,lt=p[x.type];if(x.precision!==null){if(c=n.getMaxPrecision(x.precision),c!==x.precision)Pt("WebGLProgram.getParameters:",x.precision,"not supported, using",c,"instead.")}let wt=q.morphAttributes.position||q.morphAttributes.normal||q.morphAttributes.color,Mt=wt!==void 0?wt.length:0,ve=0;if(q.morphAttributes.position!==void 0)ve=1;if(q.morphAttributes.normal!==void 0)ve=2;if(q.morphAttributes.color!==void 0)ve=3;let he,Z,rt,xt;if(lt){let Bt=Ii[lt];he=Bt.vertexShader,Z=Bt.fragmentShader}else{he=x.vertexShader,Z=x.fragmentShader;let Bt=o.getVertexShaderStage(x),be=o.getFragmentShaderStage(x);o.update(x,Bt,be),rt=Bt.id,xt=be.id}let _t=t.getRenderTarget(),Nt=t.state.buffers.depth.getReversed(),jt=G.isInstancedMesh===!0,qt=G.isBatchedMesh===!0,Yt=!!x.map,fe=!!x.matcap,Qt=!!Q,Zt=!!x.aoMap,De=!!x.lightMap,li=!!x.bumpMap&&x.wireframe===!1,ge=!!x.normalMap,Be=!!x.displacementMap,Ue=!!x.emissiveMap,Pe=!!x.metalnessMap,N=!!x.roughnessMap,hi=x.anisotropy>0,ne=x.clearcoat>0,xe=x.dispersion>0,v=x.iridescence>0,g=x.sheen>0,I=x.transmission>0,z=hi&&!!x.anisotropyMap,j=ne&&!!x.clearcoatMap,it=ne&&!!x.clearcoatNormalMap,ht=ne&&!!x.clearcoatRoughnessMap,H=v&&!!x.iridescenceMap,Y=v&&!!x.iridescenceThicknessMap,mt=g&&!!x.sheenColorMap,Tt=g&&!!x.sheenRoughnessMap,ct=!!x.specularMap,nt=!!x.specularColorMap,It=!!x.specularIntensityMap,Lt=I&&!!x.transmissionMap,ie=I&&!!x.thicknessMap,L=!!x.gradientMap,st=!!x.alphaMap,X=x.alphaTest>0,at=!!x.alphaHash,gt=!!x.extensions,K=Si;if(x.toneMapped){if(_t===null||_t.isXRRenderTarget===!0)K=t.toneMapping}let ot={shaderID:lt,shaderType:x.type,shaderName:x.name,vertexShader:he,fragmentShader:Z,defines:x.defines,customVertexShaderID:rt,customFragmentShaderID:xt,isRawShaderMaterial:x.isRawShaderMaterial===!0,glslVersion:x.glslVersion,precision:c,batching:qt,batchingColor:qt&&G._colorsTexture!==null,instancing:jt,instancingColor:jt&&G.instanceColor!==null,instancingMorph:jt&&G.morphTexture!==null,outputColorSpace:_t===null?t.outputColorSpace:_t.isXRRenderTarget===!0?_t.texture.colorSpace:$t.workingColorSpace,alphaToCoverage:!!x.alphaToCoverage,map:Yt,matcap:fe,envMap:Qt,envMapMode:Qt&&Q.mapping,envMapCubeUVHeight:et,aoMap:Zt,lightMap:De,bumpMap:li,normalMap:ge,displacementMap:Be,emissiveMap:Ue,normalMapObjectSpace:ge&&x.normalMapType===hu,normalMapTangentSpace:ge&&x.normalMapType===Ho,packedNormalMap:ge&&x.normalMapType===Ho&&Fx(x.normalMap.format),metalnessMap:Pe,roughnessMap:N,anisotropy:hi,anisotropyMap:z,clearcoat:ne,clearcoatMap:j,clearcoatNormalMap:it,clearcoatRoughnessMap:ht,dispersion:xe,iridescence:v,iridescenceMap:H,iridescenceThicknessMap:Y,sheen:g,sheenColorMap:mt,sheenRoughnessMap:Tt,specularMap:ct,specularColorMap:nt,specularIntensityMap:It,transmission:I,transmissionMap:Lt,thicknessMap:ie,gradientMap:L,opaque:x.transparent===!1&&x.blending===ws&&x.alphaToCoverage===!1,alphaMap:st,alphaTest:X,alphaHash:at,combine:x.combine,mapUv:Yt&&y(x.map.channel),aoMapUv:Zt&&y(x.aoMap.channel),lightMapUv:De&&y(x.lightMap.channel),bumpMapUv:li&&y(x.bumpMap.channel),normalMapUv:ge&&y(x.normalMap.channel),displacementMapUv:Be&&y(x.displacementMap.channel),emissiveMapUv:Ue&&y(x.emissiveMap.channel),metalnessMapUv:Pe&&y(x.metalnessMap.channel),roughnessMapUv:N&&y(x.roughnessMap.channel),anisotropyMapUv:z&&y(x.anisotropyMap.channel),clearcoatMapUv:j&&y(x.clearcoatMap.channel),clearcoatNormalMapUv:it&&y(x.clearcoatNormalMap.channel),clearcoatRoughnessMapUv:ht&&y(x.clearcoatRoughnessMap.channel),iridescenceMapUv:H&&y(x.iridescenceMap.channel),iridescenceThicknessMapUv:Y&&y(x.iridescenceThicknessMap.channel),sheenColorMapUv:mt&&y(x.sheenColorMap.channel),sheenRoughnessMapUv:Tt&&y(x.sheenRoughnessMap.channel),specularMapUv:ct&&y(x.specularMap.channel),specularColorMapUv:nt&&y(x.specularColorMap.channel),specularIntensityMapUv:It&&y(x.specularIntensityMap.channel),transmissionMapUv:Lt&&y(x.transmissionMap.channel),thicknessMapUv:ie&&y(x.thicknessMap.channel),alphaMapUv:st&&y(x.alphaMap.channel),vertexTangents:!!q.attributes.tangent&&(ge||hi),vertexNormals:!!q.attributes.normal,vertexColors:x.vertexColors,vertexAlphas:x.vertexColors===!0&&!!q.attributes.color&&q.attributes.color.itemSize===4,pointsUvs:G.isPoints===!0&&!!q.attributes.uv&&(Yt||st),fog:!!k,useFog:x.fog===!0,fogExp2:!!k&&k.isFogExp2,flatShading:x.wireframe===!1&&(x.flatShading===!0||q.attributes.normal===void 0&&ge===!1&&(x.isMeshLambertMaterial||x.isMeshPhongMaterial||x.isMeshStandardMaterial||x.isMeshPhysicalMaterial)),sizeAttenuation:x.sizeAttenuation===!0,logarithmicDepthBuffer:d,reversedDepthBuffer:Nt,skinning:G.isSkinnedMesh===!0,hasPositionAttribute:q.attributes.position!==void 0,morphTargets:q.morphAttributes.position!==void 0,morphNormals:q.morphAttributes.normal!==void 0,morphColors:q.morphAttributes.color!==void 0,morphTargetsCount:Mt,morphTextureStride:ve,numDirLights:S.directional.length,numPointLights:S.point.length,numSpotLights:S.spot.length,numSpotLightMaps:S.spotLightMap.length,numRectAreaLights:S.rectArea.length,numHemiLights:S.hemi.length,numDirLightShadows:S.directionalShadowMap.length,numPointLightShadows:S.pointShadowMap.length,numSpotLightShadows:S.spotShadowMap.length,numSpotLightShadowsWithMaps:S.numSpotLightShadowsWithMaps,numLightProbes:S.numLightProbes,numLightProbeGrids:J.length,numClippingPlanes:r.numPlanes,numClipIntersection:r.numIntersection,dithering:x.dithering,shadowMapEnabled:t.shadowMap.enabled&&V.length>0,shadowMapType:t.shadowMap.type,toneMapping:K,decodeVideoTexture:Yt&&x.map.isVideoTexture===!0&&$t.getTransfer(x.map.colorSpace)===de,decodeVideoTextureEmissive:Ue&&x.emissiveMap.isVideoTexture===!0&&$t.getTransfer(x.emissiveMap.colorSpace)===de,premultipliedAlpha:x.premultipliedAlpha,doubleSided:x.side===Ai,flipSided:x.side===qe,useDepthPacking:x.depthPacking>=0,depthPacking:x.depthPacking||0,index0AttributeName:x.index0AttributeName,extensionClipCullDistance:gt&&x.extensions.clipCullDistance===!0&&i.has("WEBGL_clip_cull_distance"),extensionMultiDraw:(gt&&x.extensions.multiDraw===!0||qt)&&i.has("WEBGL_multi_draw"),rendererExtensionParallelShaderCompile:i.has("KHR_parallel_shader_compile"),customProgramCacheKey:x.customProgramCacheKey()};return ot.vertexUv1s=l.has(1),ot.vertexUv2s=l.has(2),ot.vertexUv3s=l.has(3),l.clear(),ot}function m(x){let S=[];if(x.shaderID)S.push(x.shaderID);else S.push(x.customVertexShaderID),S.push(x.customFragmentShaderID);if(x.defines!==void 0)for(let V in x.defines)S.push(V),S.push(x.defines[V]);if(x.isRawShaderMaterial===!1)f(S,x),R(S,x),S.push(t.outputColorSpace);return S.push(x.customProgramCacheKey),S.join()}function f(x,S){x.push(S.precision),x.push(S.outputColorSpace),x.push(S.envMapMode),x.push(S.envMapCubeUVHeight),x.push(S.mapUv),x.push(S.alphaMapUv),x.push(S.lightMapUv),x.push(S.aoMapUv),x.push(S.bumpMapUv),x.push(S.normalMapUv),x.push(S.displacementMapUv),x.push(S.emissiveMapUv),x.push(S.metalnessMapUv),x.push(S.roughnessMapUv),x.push(S.anisotropyMapUv),x.push(S.clearcoatMapUv),x.push(S.clearcoatNormalMapUv),x.push(S.clearcoatRoughnessMapUv),x.push(S.iridescenceMapUv),x.push(S.iridescenceThicknessMapUv),x.push(S.sheenColorMapUv),x.push(S.sheenRoughnessMapUv),x.push(S.specularMapUv),x.push(S.specularColorMapUv),x.push(S.specularIntensityMapUv),x.push(S.transmissionMapUv),x.push(S.thicknessMapUv),x.push(S.combine),x.push(S.fogExp2),x.push(S.sizeAttenuation),x.push(S.morphTargetsCount),x.push(S.morphAttributeCount),x.push(S.numDirLights),x.push(S.numPointLights),x.push(S.numSpotLights),x.push(S.numSpotLightMaps),x.push(S.numHemiLights),x.push(S.numRectAreaLights),x.push(S.numDirLightShadows),x.push(S.numPointLightShadows),x.push(S.numSpotLightShadows),x.push(S.numSpotLightShadowsWithMaps),x.push(S.numLightProbes),x.push(S.shadowMapType),x.push(S.toneMapping),x.push(S.numClippingPlanes),x.push(S.numClipIntersection),x.push(S.depthPacking)}function R(x,S){if(a.disableAll(),S.instancing)a.enable(0);if(S.instancingColor)a.enable(1);if(S.instancingMorph)a.enable(2);if(S.matcap)a.enable(3);if(S.envMap)a.enable(4);if(S.normalMapObjectSpace)a.enable(5);if(S.normalMapTangentSpace)a.enable(6);if(S.clearcoat)a.enable(7);if(S.iridescence)a.enable(8);if(S.alphaTest)a.enable(9);if(S.vertexColors)a.enable(10);if(S.vertexAlphas)a.enable(11);if(S.vertexUv1s)a.enable(12);if(S.vertexUv2s)a.enable(13);if(S.vertexUv3s)a.enable(14);if(S.vertexTangents)a.enable(15);if(S.anisotropy)a.enable(16);if(S.alphaHash)a.enable(17);if(S.batching)a.enable(18);if(S.dispersion)a.enable(19);if(S.batchingColor)a.enable(20);if(S.gradientMap)a.enable(21);if(S.packedNormalMap)a.enable(22);if(S.vertexNormals)a.enable(23);if(x.push(a.mask),a.disableAll(),S.fog)a.enable(0);if(S.useFog)a.enable(1);if(S.flatShading)a.enable(2);if(S.logarithmicDepthBuffer)a.enable(3);if(S.reversedDepthBuffer)a.enable(4);if(S.skinning)a.enable(5);if(S.morphTargets)a.enable(6);if(S.morphNormals)a.enable(7);if(S.morphColors)a.enable(8);if(S.premultipliedAlpha)a.enable(9);if(S.shadowMapEnabled)a.enable(10);if(S.doubleSided)a.enable(11);if(S.flipSided)a.enable(12);if(S.useDepthPacking)a.enable(13);if(S.dithering)a.enable(14);if(S.transmission)a.enable(15);if(S.sheen)a.enable(16);if(S.opaque)a.enable(17);if(S.pointsUvs)a.enable(18);if(S.decodeVideoTexture)a.enable(19);if(S.decodeVideoTextureEmissive)a.enable(20);if(S.alphaToCoverage)a.enable(21);if(S.numLightProbeGrids>0)a.enable(22);if(S.hasPositionAttribute)a.enable(23);x.push(a.mask)}function A(x){let S=p[x.type],V;if(S){let C=Ii[S];V=Su.clone(C.uniforms)}else V=x.uniforms;return V}function b(x,S){let V=u.get(S);if(V!==void 0)++V.usedTimes;else V=new Dx(t,S,x,s),h.push(V),u.set(S,V);return V}function E(x){if(--x.usedTimes===0){let S=h.indexOf(x);h[S]=h[h.length-1],h.pop(),u.delete(x.cacheKey),x.destroy()}}function T(x){o.remove(x)}function P(){o.dispose()}return{getParameters:M,getProgramCacheKey:m,getUniforms:A,acquireProgram:b,releaseProgram:E,releaseShaderCache:T,programs:h,dispose:P}}function Bx(){let t=new WeakMap;function e(a){return t.has(a)}function i(a){let o=t.get(a);if(o===void 0)o={},t.set(a,o);return o}function n(a){t.delete(a)}function s(a,o,l){t.get(a)[o]=l}function r(){t=new WeakMap}return{has:e,get:i,remove:n,update:s,dispose:r}}function zx(t,e){if(t.groupOrder!==e.groupOrder)return t.groupOrder-e.groupOrder;else if(t.renderOrder!==e.renderOrder)return t.renderOrder-e.renderOrder;else if(t.material.id!==e.material.id)return t.material.id-e.material.id;else if(t.materialVariant!==e.materialVariant)return t.materialVariant-e.materialVariant;else if(t.z!==e.z)return t.z-e.z;else return t.id-e.id}function Vu(t,e){if(t.groupOrder!==e.groupOrder)return t.groupOrder-e.groupOrder;else if(t.renderOrder!==e.renderOrder)return t.renderOrder-e.renderOrder;else if(t.z!==e.z)return e.z-t.z;else return t.id-e.id}function Wu(){let t=[],e=0,i=[],n=[],s=[];function r(){e=0,i.length=0,n.length=0,s.length=0}function a(c){let p=0;if(c.isInstancedMesh)p+=2;if(c.isSkinnedMesh)p+=1;return p}function o(c,p,y,M,m,f){let R=t[e];if(R===void 0)R={id:c.id,object:c,geometry:p,material:y,materialVariant:a(c),groupOrder:M,renderOrder:c.renderOrder,z:m,group:f},t[e]=R;else R.id=c.id,R.object=c,R.geometry=p,R.material=y,R.materialVariant=a(c),R.groupOrder=M,R.renderOrder=c.renderOrder,R.z=m,R.group=f;return e++,R}function l(c,p,y,M,m,f){let R=o(c,p,y,M,m,f);if(y.transmission>0)n.push(R);else if(y.transparent===!0)s.push(R);else i.push(R)}function h(c,p,y,M,m,f){let R=o(c,p,y,M,m,f);if(y.transmission>0)n.unshift(R);else if(y.transparent===!0)s.unshift(R);else i.unshift(R)}function u(c,p,y){if(i.length>1)i.sort(c||zx);if(n.length>1)n.sort(p||Vu);if(s.length>1)s.sort(p||Vu);if(y)i.reverse(),n.reverse(),s.reverse()}function d(){for(let c=e,p=t.length;c<p;c++){let y=t[c];if(y.id===null)break;y.id=null,y.object=null,y.geometry=null,y.material=null,y.group=null}}return{opaque:i,transmissive:n,transparent:s,init:r,push:l,unshift:h,finish:d,sort:u}}function kx(){let t=new WeakMap;function e(n,s){let r=t.get(n),a;if(r===void 0)a=new Wu,t.set(n,[a]);else if(s>=r.length)a=new Wu,r.push(a);else a=r[s];return a}function i(){t=new WeakMap}return{get:e,dispose:i}}function Gx(){let t={};return{get:function(e){if(t[e.id]!==void 0)return t[e.id];let i;switch(e.type){case"DirectionalLight":i={direction:new w,color:new Gt};break;case"SpotLight":i={position:new w,direction:new w,color:new Gt,distance:0,coneCos:0,penumbraCos:0,decay:0};break;case"PointLight":i={position:new w,color:new Gt,distance:0,decay:0};break;case"HemisphereLight":i={direction:new w,skyColor:new Gt,groundColor:new Gt};break;case"RectAreaLight":i={color:new Gt,position:new w,halfWidth:new w,halfHeight:new w};break}return t[e.id]=i,i}}}function Hx(){let t={};return{get:function(e){if(t[e.id]!==void 0)return t[e.id];let i;switch(e.type){case"DirectionalLight":i={shadowIntensity:1,shadowBias:0,shadowNormalBias:0,shadowRadius:1,shadowMapSize:new Ft};break;case"SpotLight":i={shadowIntensity:1,shadowBias:0,shadowNormalBias:0,shadowRadius:1,shadowMapSize:new Ft};break;case"PointLight":i={shadowIntensity:1,shadowBias:0,shadowNormalBias:0,shadowRadius:1,shadowMapSize:new Ft,shadowCameraNear:1,shadowCameraFar:1000};break}return t[e.id]=i,i}}}var Vx=0;function Wx(t,e){return(e.castShadow?2:0)-(t.castShadow?2:0)+(e.map?1:0)-(t.map?1:0)}function Xx(t){let e=new Gx,i=Hx(),n={version:0,hash:{directionalLength:-1,pointLength:-1,spotLength:-1,rectAreaLength:-1,hemiLength:-1,numDirectionalShadows:-1,numPointShadows:-1,numSpotShadows:-1,numSpotMaps:-1,numLightProbes:-1},ambient:[0,0,0],probe:[],directional:[],directionalShadow:[],directionalShadowMap:[],directionalShadowMatrix:[],spot:[],spotLightMap:[],spotShadow:[],spotShadowMap:[],spotLightMatrix:[],rectArea:[],rectAreaLTC1:null,rectAreaLTC2:null,point:[],pointShadow:[],pointShadowMap:[],pointShadowMatrix:[],hemi:[],numSpotLightShadowsWithMaps:0,numLightProbes:0};for(let h=0;h<9;h++)n.probe.push(new w);let s=new w,r=new Ut,a=new Ut;function o(h){let u=0,d=0,c=0;for(let S=0;S<9;S++)n.probe[S].set(0,0,0);let p=0,y=0,M=0,m=0,f=0,R=0,A=0,b=0,E=0,T=0,P=0;h.sort(Wx);for(let S=0,V=h.length;S<V;S++){let C=h[S],{color:G,intensity:J,distance:k}=C,q=null;if(C.shadow&&C.shadow.map)if(C.shadow.map.texture.format===wn)q=C.shadow.map.texture;else q=C.shadow.map.depthTexture||C.shadow.map.texture;if(C.isAmbientLight)u+=G.r*J,d+=G.g*J,c+=G.b*J;else if(C.isLightProbe){for(let W=0;W<9;W++)n.probe[W].addScaledVector(C.sh.coefficients[W],J);P++}else if(C.isDirectionalLight){let W=e.get(C);if(W.color.copy(C.color).multiplyScalar(C.intensity),C.castShadow){let O=C.shadow,Q=i.get(C);Q.shadowIntensity=O.intensity,Q.shadowBias=O.bias,Q.shadowNormalBias=O.normalBias,Q.shadowRadius=O.radius,Q.shadowMapSize=O.mapSize,n.directionalShadow[p]=Q,n.directionalShadowMap[p]=q,n.directionalShadowMatrix[p]=C.shadow.matrix,R++}n.directional[p]=W,p++}else if(C.isSpotLight){let W=e.get(C);W.position.setFromMatrixPosition(C.matrixWorld),W.color.copy(G).multiplyScalar(J),W.distance=k,W.coneCos=Math.cos(C.angle),W.penumbraCos=Math.cos(C.angle*(1-C.penumbra)),W.decay=C.decay,n.spot[M]=W;let O=C.shadow;if(C.map){if(n.spotLightMap[E]=C.map,E++,O.updateMatrices(C),C.castShadow)T++}if(n.spotLightMatrix[M]=O.matrix,C.castShadow){let Q=i.get(C);Q.shadowIntensity=O.intensity,Q.shadowBias=O.bias,Q.shadowNormalBias=O.normalBias,Q.shadowRadius=O.radius,Q.shadowMapSize=O.mapSize,n.spotShadow[M]=Q,n.spotShadowMap[M]=q,b++}M++}else if(C.isRectAreaLight){let W=e.get(C);W.color.copy(G).multiplyScalar(J),W.halfWidth.set(C.width*0.5,0,0),W.halfHeight.set(0,C.height*0.5,0),n.rectArea[m]=W,m++}else if(C.isPointLight){let W=e.get(C);if(W.color.copy(C.color).multiplyScalar(C.intensity),W.distance=C.distance,W.decay=C.decay,C.castShadow){let O=C.shadow,Q=i.get(C);Q.shadowIntensity=O.intensity,Q.shadowBias=O.bias,Q.shadowNormalBias=O.normalBias,Q.shadowRadius=O.radius,Q.shadowMapSize=O.mapSize,Q.shadowCameraNear=O.camera.near,Q.shadowCameraFar=O.camera.far,n.pointShadow[y]=Q,n.pointShadowMap[y]=q,n.pointShadowMatrix[y]=C.shadow.matrix,A++}n.point[y]=W,y++}else if(C.isHemisphereLight){let W=e.get(C);W.skyColor.copy(C.color).multiplyScalar(J),W.groundColor.copy(C.groundColor).multiplyScalar(J),n.hemi[f]=W,f++}}if(m>0)if(t.has("OES_texture_float_linear")===!0)n.rectAreaLTC1=ut.LTC_FLOAT_1,n.rectAreaLTC2=ut.LTC_FLOAT_2;else n.rectAreaLTC1=ut.LTC_HALF_1,n.rectAreaLTC2=ut.LTC_HALF_2;n.ambient[0]=u,n.ambient[1]=d,n.ambient[2]=c;let x=n.hash;if(x.directionalLength!==p||x.pointLength!==y||x.spotLength!==M||x.rectAreaLength!==m||x.hemiLength!==f||x.numDirectionalShadows!==R||x.numPointShadows!==A||x.numSpotShadows!==b||x.numSpotMaps!==E||x.numLightProbes!==P)n.directional.length=p,n.spot.length=M,n.rectArea.length=m,n.point.length=y,n.hemi.length=f,n.directionalShadow.length=R,n.directionalShadowMap.length=R,n.pointShadow.length=A,n.pointShadowMap.length=A,n.spotShadow.length=b,n.spotShadowMap.length=b,n.directionalShadowMatrix.length=R,n.pointShadowMatrix.length=A,n.spotLightMatrix.length=b+E-T,n.spotLightMap.length=E,n.numSpotLightShadowsWithMaps=T,n.numLightProbes=P,x.directionalLength=p,x.pointLength=y,x.spotLength=M,x.rectAreaLength=m,x.hemiLength=f,x.numDirectionalShadows=R,x.numPointShadows=A,x.numSpotShadows=b,x.numSpotMaps=E,x.numLightProbes=P,n.version=Vx++}function l(h,u){let d=0,c=0,p=0,y=0,M=0,m=u.matrixWorldInverse;for(let f=0,R=h.length;f<R;f++){let A=h[f];if(A.isDirectionalLight){let b=n.directional[d];b.direction.setFromMatrixPosition(A.matrixWorld),s.setFromMatrixPosition(A.target.matrixWorld),b.direction.sub(s),b.direction.transformDirection(m),d++}else if(A.isSpotLight){let b=n.spot[p];b.position.setFromMatrixPosition(A.matrixWorld),b.position.applyMatrix4(m),b.direction.setFromMatrixPosition(A.matrixWorld),s.setFromMatrixPosition(A.target.matrixWorld),b.direction.sub(s),b.direction.transformDirection(m),p++}else if(A.isRectAreaLight){let b=n.rectArea[y];b.position.setFromMatrixPosition(A.matrixWorld),b.position.applyMatrix4(m),a.identity(),r.copy(A.matrixWorld),r.premultiply(m),a.extractRotation(r),b.halfWidth.set(A.width*0.5,0,0),b.halfHeight.set(0,A.height*0.5,0),b.halfWidth.applyMatrix4(a),b.halfHeight.applyMatrix4(a),y++}else if(A.isPointLight){let b=n.point[c];b.position.setFromMatrixPosition(A.matrixWorld),b.position.applyMatrix4(m),c++}else if(A.isHemisphereLight){let b=n.hemi[M];b.direction.setFromMatrixPosition(A.matrixWorld),b.direction.transformDirection(m),M++}}}return{setup:o,setupView:l,state:n}}function Xu(t){let e=new Xx(t),i=[],n=[],s=[];function r(c){d.camera=c,i.length=0,n.length=0,s.length=0}function a(c){i.push(c)}function o(c){n.push(c)}function l(c){s.push(c)}function h(){e.setup(i)}function u(c){e.setupView(i,c)}let d={lightsArray:i,shadowsArray:n,lightProbeGridArray:s,camera:null,lights:e,transmissionRenderTarget:{},textureUnits:0};return{init:r,state:d,setupLights:h,setupLightsView:u,pushLight:a,pushShadow:o,pushLightProbeGrid:l}}function qx(t){let e=new WeakMap;function i(s,r=0){let a=e.get(s),o;if(a===void 0)o=new Xu(t),e.set(s,[o]);else if(r>=a.length)o=new Xu(t),a.push(o);else o=a[r];return o}function n(){e=new WeakMap}return{get:i,dispose:n}}var Yx=`void main() {
	gl_Position = vec4( position, 1.0 );
}`,Zx=`uniform sampler2D shadow_pass;
uniform vec2 resolution;
uniform float radius;
void main() {
	const float samples = float( VSM_SAMPLES );
	float mean = 0.0;
	float squared_mean = 0.0;
	float uvStride = samples <= 1.0 ? 0.0 : 2.0 / ( samples - 1.0 );
	float uvStart = samples <= 1.0 ? 0.0 : - 1.0;
	for ( float i = 0.0; i < samples; i ++ ) {
		float uvOffset = uvStart + i * uvStride;
		#ifdef HORIZONTAL_PASS
			vec2 distribution = texture2D( shadow_pass, ( gl_FragCoord.xy + vec2( uvOffset, 0.0 ) * radius ) / resolution ).rg;
			mean += distribution.x;
			squared_mean += distribution.y * distribution.y + distribution.x * distribution.x;
		#else
			float depth = texture2D( shadow_pass, ( gl_FragCoord.xy + vec2( 0.0, uvOffset ) * radius ) / resolution ).r;
			mean += depth;
			squared_mean += depth * depth;
		#endif
	}
	mean = mean / samples;
	squared_mean = squared_mean / samples;
	float std_dev = sqrt( max( 0.0, squared_mean - mean * mean ) );
	gl_FragColor = vec4( mean, std_dev, 0.0, 1.0 );
}`,$x=[new w(1,0,0),new w(-1,0,0),new w(0,1,0),new w(0,-1,0),new w(0,0,1),new w(0,0,-1)],Jx=[new w(0,-1,0),new w(0,-1,0),new w(0,0,1),new w(0,0,-1),new w(0,-1,0),new w(0,-1,0)],qu=new Ut,Ds=new w,wl=new w;function Kx(t,e,i){let n=new zr,s=new Ft,r=new Ft,a=new ee,o=new el,l=new il,h={},u=i.maxTextureSize,d={[Kn]:qe,[qe]:Kn,[Ai]:Ai},c=new Oe({defines:{VSM_SAMPLES:8},uniforms:{shadow_pass:{value:null},resolution:{value:new Ft},radius:{value:4}},vertexShader:Yx,fragmentShader:Zx}),p=c.clone();p.defines.HORIZONTAL_PASS=1;let y=new Qe;y.setAttribute("position",new Ie(new Float32Array([-1,-1,0.5,3,-1,0.5,-1,3,0.5]),3));let M=new Ae(y,c),m=this;this.enabled=!1,this.autoUpdate=!0,this.needsUpdate=!1,this.type=Ms;let f=this.type;this.render=function(T,P,x){if(m.enabled===!1)return;if(m.autoUpdate===!1&&m.needsUpdate===!1)return;if(T.length===0)return;if(this.type===Sc)Pt("WebGLShadowMap: PCFSoftShadowMap has been deprecated. Using PCFShadowMap instead."),this.type=Ms;let S=t.getRenderTarget(),V=t.getActiveCubeFace(),C=t.getActiveMipmapLevel(),G=t.state;if(G.setBlending(Ri),G.buffers.depth.getReversed()===!0)G.buffers.color.setClear(0,0,0,0);else G.buffers.color.setClear(1,1,1,1);G.buffers.depth.setTest(!0),G.setScissorTest(!1);let J=f!==this.type;if(J)P.traverse(function(k){if(k.material)if(Array.isArray(k.material))k.material.forEach((q)=>q.needsUpdate=!0);else k.material.needsUpdate=!0});for(let k=0,q=T.length;k<q;k++){let W=T[k],O=W.shadow;if(O===void 0){Pt("WebGLShadowMap:",W,"has no shadow.");continue}if(O.autoUpdate===!1&&O.needsUpdate===!1)continue;s.copy(O.mapSize);let Q=O.getFrameExtents();if(s.multiply(Q),r.copy(O.mapSize),s.x>u||s.y>u){if(s.x>u)r.x=Math.floor(u/Q.x),s.x=r.x*Q.x,O.mapSize.x=r.x;if(s.y>u)r.y=Math.floor(u/Q.y),s.y=r.y*Q.y,O.mapSize.y=r.y}let et=t.state.buffers.depth.getReversed();if(O.camera._reversedDepth=et,O.map===null||J===!0){if(O.map!==null){if(O.map.depthTexture!==null)O.map.depthTexture.dispose(),O.map.depthTexture=null;O.map.dispose()}if(this.type===Jn){if(W.isPointLight){Pt("WebGLShadowMap: VSM shadow maps are not supported for PointLights. Use PCF or BasicShadowMap instead.");continue}O.map=new pi(s.x,s.y,{format:wn,type:Hi,minFilter:je,magFilter:je,generateMipmaps:!1}),O.map.texture.name=W.name+".shadowMap",O.map.depthTexture=new an(s.x,s.y,Gi),O.map.depthTexture.name=W.name+".shadowMapDepth",O.map.depthTexture.format=Sn,O.map.depthTexture.compareFunction=null,O.map.depthTexture.minFilter=nn,O.map.depthTexture.magFilter=nn}else{if(W.isPointLight)O.map=new Rl(s.x),O.map.depthTexture=new Ko(s.x,sn);else O.map=new pi(s.x,s.y),O.map.depthTexture=new an(s.x,s.y,sn);if(O.map.depthTexture.name=W.name+".shadowMap",O.map.depthTexture.format=Sn,this.type===Ms)O.map.depthTexture.compareFunction=et?Cr:Rr,O.map.depthTexture.minFilter=je,O.map.depthTexture.magFilter=je;else O.map.depthTexture.compareFunction=null,O.map.depthTexture.minFilter=nn,O.map.depthTexture.magFilter=nn}O.camera.updateProjectionMatrix()}let lt=O.map.isWebGLCubeRenderTarget?6:1;for(let wt=0;wt<lt;wt++){if(O.map.isWebGLCubeRenderTarget)t.setRenderTarget(O.map,wt),t.clear();else{if(wt===0)t.setRenderTarget(O.map),t.clear();let Mt=O.getViewport(wt);a.set(r.x*Mt.x,r.y*Mt.y,r.x*Mt.z,r.y*Mt.w),G.viewport(a)}if(W.isPointLight){let{camera:Mt,matrix:ve}=O,he=W.distance||Mt.far;if(he!==Mt.far)Mt.far=he,Mt.updateProjectionMatrix();Ds.setFromMatrixPosition(W.matrixWorld),Mt.position.copy(Ds),wl.copy(Mt.position),wl.add($x[wt]),Mt.up.copy(Jx[wt]),Mt.lookAt(wl),Mt.updateMatrixWorld(),ve.makeTranslation(-Ds.x,-Ds.y,-Ds.z),qu.multiplyMatrices(Mt.projectionMatrix,Mt.matrixWorldInverse),O._frustum.setFromProjectionMatrix(qu,Mt.coordinateSystem,Mt.reversedDepth)}else O.updateMatrices(W);n=O.getFrustum(),b(P,x,O.camera,W,this.type)}if(O.isPointLightShadow!==!0&&this.type===Jn)R(O,x);O.needsUpdate=!1}f=this.type,m.needsUpdate=!1,t.setRenderTarget(S,V,C)};function R(T,P){let x=e.update(M);if(c.defines.VSM_SAMPLES!==T.blurSamples)c.defines.VSM_SAMPLES=T.blurSamples,p.defines.VSM_SAMPLES=T.blurSamples,c.needsUpdate=!0,p.needsUpdate=!0;if(T.mapPass===null)T.mapPass=new pi(s.x,s.y,{format:wn,type:Hi});c.uniforms.shadow_pass.value=T.map.depthTexture,c.uniforms.resolution.value=T.mapSize,c.uniforms.radius.value=T.radius,t.setRenderTarget(T.mapPass),t.clear(),t.renderBufferDirect(P,null,x,c,M,null),p.uniforms.shadow_pass.value=T.mapPass.texture,p.uniforms.resolution.value=T.mapSize,p.uniforms.radius.value=T.radius,t.setRenderTarget(T.map),t.clear(),t.renderBufferDirect(P,null,x,p,M,null)}function A(T,P,x,S){let V=null,C=x.isPointLight===!0?T.customDistanceMaterial:T.customDepthMaterial;if(C!==void 0)V=C;else if(V=x.isPointLight===!0?l:o,t.localClippingEnabled&&P.clipShadows===!0&&Array.isArray(P.clippingPlanes)&&P.clippingPlanes.length!==0||P.displacementMap&&P.displacementScale!==0||P.alphaMap&&P.alphaTest>0||P.map&&P.alphaTest>0||P.alphaToCoverage===!0){let G=V.uuid,J=P.uuid,k=h[G];if(k===void 0)k={},h[G]=k;let q=k[J];if(q===void 0)q=V.clone(),k[J]=q,P.addEventListener("dispose",E);V=q}if(V.visible=P.visible,V.wireframe=P.wireframe,S===Jn)V.side=P.shadowSide!==null?P.shadowSide:P.side;else V.side=P.shadowSide!==null?P.shadowSide:d[P.side];if(V.alphaMap=P.alphaMap,V.alphaTest=P.alphaToCoverage===!0?0.5:P.alphaTest,V.map=P.map,V.clipShadows=P.clipShadows,V.clippingPlanes=P.clippingPlanes,V.clipIntersection=P.clipIntersection,V.displacementMap=P.displacementMap,V.displacementScale=P.displacementScale,V.displacementBias=P.displacementBias,V.wireframeLinewidth=P.wireframeLinewidth,V.linewidth=P.linewidth,x.isPointLight===!0&&V.isMeshDistanceMaterial===!0){let G=t.properties.get(V);G.light=x}return V}function b(T,P,x,S,V){if(T.visible===!1)return;if(T.layers.test(P.layers)&&(T.isMesh||T.isLine||T.isPoints)){if((T.castShadow||T.receiveShadow&&V===Jn)&&(!T.frustumCulled||n.intersectsObject(T))){T.modelViewMatrix.multiplyMatrices(x.matrixWorldInverse,T.matrixWorld);let J=e.update(T),k=T.material;if(Array.isArray(k)){let q=J.groups;for(let W=0,O=q.length;W<O;W++){let Q=q[W],et=k[Q.materialIndex];if(et&&et.visible){let lt=A(T,et,S,V);T.onBeforeShadow(t,T,P,x,J,lt,Q),t.renderBufferDirect(x,null,J,lt,T,Q),T.onAfterShadow(t,T,P,x,J,lt,Q)}}}else if(k.visible){let q=A(T,k,S,V);T.onBeforeShadow(t,T,P,x,J,q,null),t.renderBufferDirect(x,null,J,q,T,null),T.onAfterShadow(t,T,P,x,J,q,null)}}}let G=T.children;for(let J=0,k=G.length;J<k;J++)b(G[J],P,x,S,V)}function E(T){T.target.removeEventListener("dispose",E);for(let x in h){let S=h[x],V=T.target.uuid;if(V in S)S[V].dispose(),delete S[V]}}}function jx(t,e){function i(){let L=!1,st=new ee,X=null,at=new ee(0,0,0,0);return{setMask:function(gt){if(X!==gt&&!L)t.colorMask(gt,gt,gt,gt),X=gt},setLocked:function(gt){L=gt},setClear:function(gt,K,ot,Bt,be){if(be===!0)gt*=Bt,K*=Bt,ot*=Bt;if(st.set(gt,K,ot,Bt),at.equals(st)===!1)t.clearColor(gt,K,ot,Bt),at.copy(st)},reset:function(){L=!1,X=null,at.set(-1,0,0,0)}}}function n(){let L=!1,st=!1,X=null,at=null,gt=null;return{setReversed:function(K){if(st!==K){let ot=e.get("EXT_clip_control");if(K)ot.clipControlEXT(ot.LOWER_LEFT_EXT,ot.ZERO_TO_ONE_EXT);else ot.clipControlEXT(ot.LOWER_LEFT_EXT,ot.NEGATIVE_ONE_TO_ONE_EXT);st=K;let Bt=gt;gt=null,this.setClear(Bt)}},getReversed:function(){return st},setTest:function(K){if(K)_t(t.DEPTH_TEST);else Nt(t.DEPTH_TEST)},setMask:function(K){if(X!==K&&!L)t.depthMask(K),X=K},setFunc:function(K){if(st)K=vu[K];if(at!==K){switch(K){case Vc:t.depthFunc(t.NEVER);break;case Wc:t.depthFunc(t.ALWAYS);break;case Xc:t.depthFunc(t.LESS);break;case Ka:t.depthFunc(t.LEQUAL);break;case qc:t.depthFunc(t.EQUAL);break;case Yc:t.depthFunc(t.GEQUAL);break;case Zc:t.depthFunc(t.GREATER);break;case $c:t.depthFunc(t.NOTEQUAL);break;default:t.depthFunc(t.LEQUAL)}at=K}},setLocked:function(K){L=K},setClear:function(K){if(gt!==K){if(gt=K,st)K=1-K;t.clearDepth(K)}},reset:function(){L=!1,X=null,at=null,gt=null,st=!1}}}function s(){let L=!1,st=null,X=null,at=null,gt=null,K=null,ot=null,Bt=null,be=null;return{setTest:function(pe){if(!L)if(pe)_t(t.STENCIL_TEST);else Nt(t.STENCIL_TEST)},setMask:function(pe){if(st!==pe&&!L)t.stencilMask(pe),st=pe},setFunc:function(pe,wi,Ni){if(X!==pe||at!==wi||gt!==Ni)t.stencilFunc(pe,wi,Ni),X=pe,at=wi,gt=Ni},setOp:function(pe,wi,Ni){if(K!==pe||ot!==wi||Bt!==Ni)t.stencilOp(pe,wi,Ni),K=pe,ot=wi,Bt=Ni},setLocked:function(pe){L=pe},setClear:function(pe){if(be!==pe)t.clearStencil(pe),be=pe},reset:function(){L=!1,st=null,X=null,at=null,gt=null,K=null,ot=null,Bt=null,be=null}}}let r=new i,a=new n,o=new s,l=new WeakMap,h=new WeakMap,u={},d={},c={},p=new WeakMap,y=[],M=null,m=!1,f=null,R=null,A=null,b=null,E=null,T=null,P=null,x=new Gt(0,0,0),S=0,V=!1,C=null,G=null,J=null,k=null,q=null,W=t.getParameter(t.MAX_COMBINED_TEXTURE_IMAGE_UNITS),O=!1,Q=0,et=t.getParameter(t.VERSION);if(et.indexOf("WebGL")!==-1)Q=parseFloat(/^WebGL (\d)/.exec(et)[1]),O=Q>=1;else if(et.indexOf("OpenGL ES")!==-1)Q=parseFloat(/^OpenGL ES (\d)/.exec(et)[1]),O=Q>=2;let lt=null,wt={},Mt=t.getParameter(t.SCISSOR_BOX),ve=t.getParameter(t.VIEWPORT),he=new ee().fromArray(Mt),Z=new ee().fromArray(ve);function rt(L,st,X,at){let gt=new Uint8Array(4),K=t.createTexture();t.bindTexture(L,K),t.texParameteri(L,t.TEXTURE_MIN_FILTER,t.NEAREST),t.texParameteri(L,t.TEXTURE_MAG_FILTER,t.NEAREST);for(let ot=0;ot<X;ot++)if(L===t.TEXTURE_3D||L===t.TEXTURE_2D_ARRAY)t.texImage3D(st,0,t.RGBA,1,1,at,0,t.RGBA,t.UNSIGNED_BYTE,gt);else t.texImage2D(st+ot,0,t.RGBA,1,1,0,t.RGBA,t.UNSIGNED_BYTE,gt);return K}let xt={};xt[t.TEXTURE_2D]=rt(t.TEXTURE_2D,t.TEXTURE_2D,1),xt[t.TEXTURE_CUBE_MAP]=rt(t.TEXTURE_CUBE_MAP,t.TEXTURE_CUBE_MAP_POSITIVE_X,6),xt[t.TEXTURE_2D_ARRAY]=rt(t.TEXTURE_2D_ARRAY,t.TEXTURE_2D_ARRAY,1,1),xt[t.TEXTURE_3D]=rt(t.TEXTURE_3D,t.TEXTURE_3D,1,1),r.setClear(0,0,0,1),a.setClear(1),o.setClear(0),_t(t.DEPTH_TEST),a.setFunc(Ka),li(!1),ge(Ya),_t(t.CULL_FACE),Zt(Ri);function _t(L){if(u[L]!==!0)t.enable(L),u[L]=!0}function Nt(L){if(u[L]!==!1)t.disable(L),u[L]=!1}function jt(L,st){if(c[L]!==st){if(t.bindFramebuffer(L,st),c[L]=st,L===t.DRAW_FRAMEBUFFER)c[t.FRAMEBUFFER]=st;if(L===t.FRAMEBUFFER)c[t.DRAW_FRAMEBUFFER]=st;return!0}return!1}function qt(L,st){let X=y,at=!1;if(L){if(X=p.get(st),X===void 0)X=[],p.set(st,X);let gt=L.textures;if(X.length!==gt.length||X[0]!==t.COLOR_ATTACHMENT0){for(let K=0,ot=gt.length;K<ot;K++)X[K]=t.COLOR_ATTACHMENT0+K;X.length=gt.length,at=!0}}else if(X[0]!==t.BACK)X[0]=t.BACK,at=!0;if(at)t.drawBuffers(X)}function Yt(L){if(M!==L)return t.useProgram(L),M=L,!0;return!1}let fe={[jn]:t.FUNC_ADD,[wc]:t.FUNC_SUBTRACT,[Ec]:t.FUNC_REVERSE_SUBTRACT};fe[Tc]=t.MIN,fe[Ac]=t.MAX;let Qt={[Rc]:t.ZERO,[Cc]:t.ONE,[Pc]:t.SRC_COLOR,[Lc]:t.SRC_ALPHA,[Bc]:t.SRC_ALPHA_SATURATE,[Fc]:t.DST_COLOR,[Dc]:t.DST_ALPHA,[Ic]:t.ONE_MINUS_SRC_COLOR,[Nc]:t.ONE_MINUS_SRC_ALPHA,[Oc]:t.ONE_MINUS_DST_COLOR,[Uc]:t.ONE_MINUS_DST_ALPHA,[zc]:t.CONSTANT_COLOR,[kc]:t.ONE_MINUS_CONSTANT_COLOR,[Gc]:t.CONSTANT_ALPHA,[Hc]:t.ONE_MINUS_CONSTANT_ALPHA};function Zt(L,st,X,at,gt,K,ot,Bt,be,pe){if(L===Ri){if(m===!0)Nt(t.BLEND),m=!1;return}if(m===!1)_t(t.BLEND),m=!0;if(L!==Mc){if(L!==f||pe!==V){if(R!==jn||E!==jn)t.blendEquation(t.FUNC_ADD),R=jn,E=jn;if(pe)switch(L){case ws:t.blendFuncSeparate(t.ONE,t.ONE_MINUS_SRC_ALPHA,t.ONE,t.ONE_MINUS_SRC_ALPHA);break;case Za:t.blendFunc(t.ONE,t.ONE);break;case $a:t.blendFuncSeparate(t.ZERO,t.ONE_MINUS_SRC_COLOR,t.ZERO,t.ONE);break;case Ja:t.blendFuncSeparate(t.DST_COLOR,t.ONE_MINUS_SRC_ALPHA,t.ZERO,t.ONE);break;default:Dt("WebGLState: Invalid blending: ",L);break}else switch(L){case ws:t.blendFuncSeparate(t.SRC_ALPHA,t.ONE_MINUS_SRC_ALPHA,t.ONE,t.ONE_MINUS_SRC_ALPHA);break;case Za:t.blendFuncSeparate(t.SRC_ALPHA,t.ONE,t.ONE,t.ONE);break;case $a:Dt("WebGLState: SubtractiveBlending requires material.premultipliedAlpha = true");break;case Ja:Dt("WebGLState: MultiplyBlending requires material.premultipliedAlpha = true");break;default:Dt("WebGLState: Invalid blending: ",L);break}A=null,b=null,T=null,P=null,x.set(0,0,0),S=0,f=L,V=pe}return}if(gt=gt||st,K=K||X,ot=ot||at,st!==R||gt!==E)t.blendEquationSeparate(fe[st],fe[gt]),R=st,E=gt;if(X!==A||at!==b||K!==T||ot!==P)t.blendFuncSeparate(Qt[X],Qt[at],Qt[K],Qt[ot]),A=X,b=at,T=K,P=ot;if(Bt.equals(x)===!1||be!==S)t.blendColor(Bt.r,Bt.g,Bt.b,be),x.copy(Bt),S=be;f=L,V=!1}function De(L,st){L.side===Ai?Nt(t.CULL_FACE):_t(t.CULL_FACE);let X=L.side===qe;if(st)X=!X;li(X),L.blending===ws&&L.transparent===!1?Zt(Ri):Zt(L.blending,L.blendEquation,L.blendSrc,L.blendDst,L.blendEquationAlpha,L.blendSrcAlpha,L.blendDstAlpha,L.blendColor,L.blendAlpha,L.premultipliedAlpha),a.setFunc(L.depthFunc),a.setTest(L.depthTest),a.setMask(L.depthWrite),r.setMask(L.colorWrite);let at=L.stencilWrite;if(o.setTest(at),at)o.setMask(L.stencilWriteMask),o.setFunc(L.stencilFunc,L.stencilRef,L.stencilFuncMask),o.setOp(L.stencilFail,L.stencilZFail,L.stencilZPass);Ue(L.polygonOffset,L.polygonOffsetFactor,L.polygonOffsetUnits),L.alphaToCoverage===!0?_t(t.SAMPLE_ALPHA_TO_COVERAGE):Nt(t.SAMPLE_ALPHA_TO_COVERAGE)}function li(L){if(C!==L){if(L)t.frontFace(t.CW);else t.frontFace(t.CCW);C=L}}function ge(L){if(L!==vc){if(_t(t.CULL_FACE),L!==G)if(L===Ya)t.cullFace(t.BACK);else if(L===bc)t.cullFace(t.FRONT);else t.cullFace(t.FRONT_AND_BACK)}else Nt(t.CULL_FACE);G=L}function Be(L){if(L!==J){if(O)t.lineWidth(L);J=L}}function Ue(L,st,X){if(L){if(_t(t.POLYGON_OFFSET_FILL),k!==st||q!==X){if(k=st,q=X,a.getReversed())st=-st;t.polygonOffset(st,X)}}else Nt(t.POLYGON_OFFSET_FILL)}function Pe(L){if(L)_t(t.SCISSOR_TEST);else Nt(t.SCISSOR_TEST)}function N(L){if(L===void 0)L=t.TEXTURE0+W-1;if(lt!==L)t.activeTexture(L),lt=L}function hi(L,st,X){if(X===void 0)if(lt===null)X=t.TEXTURE0+W-1;else X=lt;let at=wt[X];if(at===void 0)at={type:void 0,texture:void 0},wt[X]=at;if(at.type!==L||at.texture!==st){if(lt!==X)t.activeTexture(X),lt=X;t.bindTexture(L,st||xt[L]),at.type=L,at.texture=st}}function ne(){let L=wt[lt];if(L!==void 0&&L.type!==void 0)t.bindTexture(L.type,null),L.type=void 0,L.texture=void 0}function xe(){try{t.compressedTexImage2D(...arguments)}catch(L){Dt("WebGLState:",L)}}function v(){try{t.compressedTexImage3D(...arguments)}catch(L){Dt("WebGLState:",L)}}function g(){try{t.texSubImage2D(...arguments)}catch(L){Dt("WebGLState:",L)}}function I(){try{t.texSubImage3D(...arguments)}catch(L){Dt("WebGLState:",L)}}function z(){try{t.compressedTexSubImage2D(...arguments)}catch(L){Dt("WebGLState:",L)}}function j(){try{t.compressedTexSubImage3D(...arguments)}catch(L){Dt("WebGLState:",L)}}function it(){try{t.texStorage2D(...arguments)}catch(L){Dt("WebGLState:",L)}}function ht(){try{t.texStorage3D(...arguments)}catch(L){Dt("WebGLState:",L)}}function H(){try{t.texImage2D(...arguments)}catch(L){Dt("WebGLState:",L)}}function Y(){try{t.texImage3D(...arguments)}catch(L){Dt("WebGLState:",L)}}function mt(L){if(d[L]!==void 0)return d[L];else return t.getParameter(L)}function Tt(L,st){if(d[L]!==st)t.pixelStorei(L,st),d[L]=st}function ct(L){if(he.equals(L)===!1)t.scissor(L.x,L.y,L.z,L.w),he.copy(L)}function nt(L){if(Z.equals(L)===!1)t.viewport(L.x,L.y,L.z,L.w),Z.copy(L)}function It(L,st){let X=h.get(st);if(X===void 0)X=new WeakMap,h.set(st,X);let at=X.get(L);if(at===void 0)at=t.getUniformBlockIndex(st,L.name),X.set(L,at)}function Lt(L,st){let at=h.get(st).get(L);if(l.get(st)!==at)t.uniformBlockBinding(st,at,L.__bindingPointIndex),l.set(st,at)}function ie(){t.disable(t.BLEND),t.disable(t.CULL_FACE),t.disable(t.DEPTH_TEST),t.disable(t.POLYGON_OFFSET_FILL),t.disable(t.SCISSOR_TEST),t.disable(t.STENCIL_TEST),t.disable(t.SAMPLE_ALPHA_TO_COVERAGE),t.blendEquation(t.FUNC_ADD),t.blendFunc(t.ONE,t.ZERO),t.blendFuncSeparate(t.ONE,t.ZERO,t.ONE,t.ZERO),t.blendColor(0,0,0,0),t.colorMask(!0,!0,!0,!0),t.clearColor(0,0,0,0),t.depthMask(!0),t.depthFunc(t.LESS),a.setReversed(!1),t.clearDepth(1),t.stencilMask(4294967295),t.stencilFunc(t.ALWAYS,0,4294967295),t.stencilOp(t.KEEP,t.KEEP,t.KEEP),t.clearStencil(0),t.cullFace(t.BACK),t.frontFace(t.CCW),t.polygonOffset(0,0),t.activeTexture(t.TEXTURE0),t.bindFramebuffer(t.FRAMEBUFFER,null),t.bindFramebuffer(t.DRAW_FRAMEBUFFER,null),t.bindFramebuffer(t.READ_FRAMEBUFFER,null),t.useProgram(null),t.lineWidth(1),t.scissor(0,0,t.canvas.width,t.canvas.height),t.viewport(0,0,t.canvas.width,t.canvas.height),t.pixelStorei(t.PACK_ALIGNMENT,4),t.pixelStorei(t.UNPACK_ALIGNMENT,4),t.pixelStorei(t.UNPACK_FLIP_Y_WEBGL,!1),t.pixelStorei(t.UNPACK_PREMULTIPLY_ALPHA_WEBGL,!1),t.pixelStorei(t.UNPACK_COLORSPACE_CONVERSION_WEBGL,t.BROWSER_DEFAULT_WEBGL),t.pixelStorei(t.PACK_ROW_LENGTH,0),t.pixelStorei(t.PACK_SKIP_PIXELS,0),t.pixelStorei(t.PACK_SKIP_ROWS,0),t.pixelStorei(t.UNPACK_ROW_LENGTH,0),t.pixelStorei(t.UNPACK_IMAGE_HEIGHT,0),t.pixelStorei(t.UNPACK_SKIP_PIXELS,0),t.pixelStorei(t.UNPACK_SKIP_ROWS,0),t.pixelStorei(t.UNPACK_SKIP_IMAGES,0),u={},d={},lt=null,wt={},c={},p=new WeakMap,y=[],M=null,m=!1,f=null,R=null,A=null,b=null,E=null,T=null,P=null,x=new Gt(0,0,0),S=0,V=!1,C=null,G=null,J=null,k=null,q=null,he.set(0,0,t.canvas.width,t.canvas.height),Z.set(0,0,t.canvas.width,t.canvas.height),r.reset(),a.reset(),o.reset()}return{buffers:{color:r,depth:a,stencil:o},enable:_t,disable:Nt,bindFramebuffer:jt,drawBuffers:qt,useProgram:Yt,setBlending:Zt,setMaterial:De,setFlipSided:li,setCullFace:ge,setLineWidth:Be,setPolygonOffset:Ue,setScissorTest:Pe,activeTexture:N,bindTexture:hi,unbindTexture:ne,compressedTexImage2D:xe,compressedTexImage3D:v,texImage2D:H,texImage3D:Y,pixelStorei:Tt,getParameter:mt,updateUBOMapping:It,uniformBlockBinding:Lt,texStorage2D:it,texStorage3D:ht,texSubImage2D:g,texSubImage3D:I,compressedTexSubImage2D:z,compressedTexSubImage3D:j,scissor:ct,viewport:nt,reset:ie}}function Qx(t,e,i,n,s,r,a){let o=e.has("WEBGL_multisampled_render_to_texture")?e.get("WEBGL_multisampled_render_to_texture"):null,l=typeof navigator>"u"?!1:/OculusBrowser/g.test(navigator.userAgent),h=new Ft,u=new WeakMap,d=new Set,c,p=new WeakMap,y=!1;try{y=typeof OffscreenCanvas<"u"&&new OffscreenCanvas(1,1).getContext("2d")!==null}catch(v){}function M(v,g){return y?new OffscreenCanvas(v,g):Ss("canvas")}function m(v,g,I){let z=1,j=xe(v);if(j.width>I||j.height>I)z=I/Math.max(j.width,j.height);if(z<1)if(typeof HTMLImageElement<"u"&&v instanceof HTMLImageElement||typeof HTMLCanvasElement<"u"&&v instanceof HTMLCanvasElement||typeof ImageBitmap<"u"&&v instanceof ImageBitmap||typeof VideoFrame<"u"&&v instanceof VideoFrame){let it=Math.floor(z*j.width),ht=Math.floor(z*j.height);if(c===void 0)c=M(it,ht);let H=g?M(it,ht):c;return H.width=it,H.height=ht,H.getContext("2d").drawImage(v,0,0,it,ht),Pt("WebGLRenderer: Texture has been resized from ("+j.width+"x"+j.height+") to ("+it+"x"+ht+")."),H}else{if("data"in v)Pt("WebGLRenderer: Image in DataTexture is too big ("+j.width+"x"+j.height+").");return v}return v}function f(v){return v.generateMipmaps}function R(v){t.generateMipmap(v)}function A(v){if(v.isWebGLCubeRenderTarget)return t.TEXTURE_CUBE_MAP;if(v.isWebGL3DRenderTarget)return t.TEXTURE_3D;if(v.isWebGLArrayRenderTarget||v.isCompressedArrayTexture)return t.TEXTURE_2D_ARRAY;return t.TEXTURE_2D}function b(v,g,I,z,j,it=!1){if(v!==null){if(t[v]!==void 0)return t[v];Pt("WebGLRenderer: Attempt to use non-existing WebGL internal format '"+v+"'")}let ht;if(z){if(ht=e.get("EXT_texture_norm16"),!ht)Pt("WebGLRenderer: Unable to use normalized textures without EXT_texture_norm16 extension")}let H=g;if(g===t.RED){if(I===t.FLOAT)H=t.R32F;if(I===t.HALF_FLOAT)H=t.R16F;if(I===t.UNSIGNED_BYTE)H=t.R8;if(I===t.UNSIGNED_SHORT&&ht)H=ht.R16_EXT;if(I===t.SHORT&&ht)H=ht.R16_SNORM_EXT}if(g===t.RED_INTEGER){if(I===t.UNSIGNED_BYTE)H=t.R8UI;if(I===t.UNSIGNED_SHORT)H=t.R16UI;if(I===t.UNSIGNED_INT)H=t.R32UI;if(I===t.BYTE)H=t.R8I;if(I===t.SHORT)H=t.R16I;if(I===t.INT)H=t.R32I}if(g===t.RG){if(I===t.FLOAT)H=t.RG32F;if(I===t.HALF_FLOAT)H=t.RG16F;if(I===t.UNSIGNED_BYTE)H=t.RG8;if(I===t.UNSIGNED_SHORT&&ht)H=ht.RG16_EXT;if(I===t.SHORT&&ht)H=ht.RG16_SNORM_EXT}if(g===t.RG_INTEGER){if(I===t.UNSIGNED_BYTE)H=t.RG8UI;if(I===t.UNSIGNED_SHORT)H=t.RG16UI;if(I===t.UNSIGNED_INT)H=t.RG32UI;if(I===t.BYTE)H=t.RG8I;if(I===t.SHORT)H=t.RG16I;if(I===t.INT)H=t.RG32I}if(g===t.RGB_INTEGER){if(I===t.UNSIGNED_BYTE)H=t.RGB8UI;if(I===t.UNSIGNED_SHORT)H=t.RGB16UI;if(I===t.UNSIGNED_INT)H=t.RGB32UI;if(I===t.BYTE)H=t.RGB8I;if(I===t.SHORT)H=t.RGB16I;if(I===t.INT)H=t.RGB32I}if(g===t.RGBA_INTEGER){if(I===t.UNSIGNED_BYTE)H=t.RGBA8UI;if(I===t.UNSIGNED_SHORT)H=t.RGBA16UI;if(I===t.UNSIGNED_INT)H=t.RGBA32UI;if(I===t.BYTE)H=t.RGBA8I;if(I===t.SHORT)H=t.RGBA16I;if(I===t.INT)H=t.RGBA32I}if(g===t.RGB){if(I===t.UNSIGNED_SHORT&&ht)H=ht.RGB16_EXT;if(I===t.SHORT&&ht)H=ht.RGB16_SNORM_EXT;if(I===t.UNSIGNED_INT_5_9_9_9_REV)H=t.RGB9_E5;if(I===t.UNSIGNED_INT_10F_11F_11F_REV)H=t.R11F_G11F_B10F}if(g===t.RGBA){let Y=it?Wo:$t.getTransfer(j);if(I===t.FLOAT)H=t.RGBA32F;if(I===t.HALF_FLOAT)H=t.RGBA16F;if(I===t.UNSIGNED_BYTE)H=Y===de?t.SRGB8_ALPHA8:t.RGBA8;if(I===t.UNSIGNED_SHORT&&ht)H=ht.RGBA16_EXT;if(I===t.SHORT&&ht)H=ht.RGBA16_SNORM_EXT;if(I===t.UNSIGNED_SHORT_4_4_4_4)H=t.RGBA4;if(I===t.UNSIGNED_SHORT_5_5_5_1)H=t.RGB5_A1}if(H===t.R16F||H===t.R32F||H===t.RG16F||H===t.RG32F||H===t.RGBA16F||H===t.RGBA32F)e.get("EXT_color_buffer_float");return H}function E(v,g){let I;if(v){if(g===null||g===sn||g===ts)I=t.DEPTH24_STENCIL8;else if(g===Gi)I=t.DEPTH32F_STENCIL8;else if(g===As)I=t.DEPTH24_STENCIL8,Pt("DepthTexture: 16 bit depth attachment is not supported with stencil. Using 24-bit attachment.")}else if(g===null||g===sn||g===ts)I=t.DEPTH_COMPONENT24;else if(g===Gi)I=t.DEPTH_COMPONENT32F;else if(g===As)I=t.DEPTH_COMPONENT16;return I}function T(v,g){if(f(v)===!0||v.isFramebufferTexture&&v.minFilter!==nn&&v.minFilter!==je)return Math.log2(Math.max(g.width,g.height))+1;else if(v.mipmaps!==void 0&&v.mipmaps.length>0)return v.mipmaps.length;else if(v.isCompressedTexture&&Array.isArray(v.image))return g.mipmaps.length;else return 1}function P(v){let g=v.target;if(g.removeEventListener("dispose",P),S(g),g.isVideoTexture)u.delete(g);if(g.isHTMLTexture)d.delete(g)}function x(v){let g=v.target;g.removeEventListener("dispose",x),C(g)}function S(v){let g=n.get(v);if(g.__webglInit===void 0)return;let I=v.source,z=p.get(I);if(z){let j=z[g.__cacheKey];if(j.usedTimes--,j.usedTimes===0)V(v);if(Object.keys(z).length===0)p.delete(I)}n.remove(v)}function V(v){let g=n.get(v);t.deleteTexture(g.__webglTexture);let I=v.source,z=p.get(I);delete z[g.__cacheKey],a.memory.textures--}function C(v){let g=n.get(v);if(v.depthTexture)v.depthTexture.dispose(),n.remove(v.depthTexture);if(v.isWebGLCubeRenderTarget)for(let z=0;z<6;z++){if(Array.isArray(g.__webglFramebuffer[z]))for(let j=0;j<g.__webglFramebuffer[z].length;j++)t.deleteFramebuffer(g.__webglFramebuffer[z][j]);else t.deleteFramebuffer(g.__webglFramebuffer[z]);if(g.__webglDepthbuffer)t.deleteRenderbuffer(g.__webglDepthbuffer[z])}else{if(Array.isArray(g.__webglFramebuffer))for(let z=0;z<g.__webglFramebuffer.length;z++)t.deleteFramebuffer(g.__webglFramebuffer[z]);else t.deleteFramebuffer(g.__webglFramebuffer);if(g.__webglDepthbuffer)t.deleteRenderbuffer(g.__webglDepthbuffer);if(g.__webglMultisampledFramebuffer)t.deleteFramebuffer(g.__webglMultisampledFramebuffer);if(g.__webglColorRenderbuffer){for(let z=0;z<g.__webglColorRenderbuffer.length;z++)if(g.__webglColorRenderbuffer[z])t.deleteRenderbuffer(g.__webglColorRenderbuffer[z])}if(g.__webglDepthRenderbuffer)t.deleteRenderbuffer(g.__webglDepthRenderbuffer)}let I=v.textures;for(let z=0,j=I.length;z<j;z++){let it=n.get(I[z]);if(it.__webglTexture)t.deleteTexture(it.__webglTexture),a.memory.textures--;n.remove(I[z])}n.remove(v)}let G=0;function J(){G=0}function k(){return G}function q(v){G=v}function W(){let v=G;if(v>=s.maxTextures)Pt("WebGLTextures: Trying to use "+v+" texture units while this GPU supports only "+s.maxTextures);return G+=1,v}function O(v){let g=[];return g.push(v.wrapS),g.push(v.wrapT),g.push(v.wrapR||0),g.push(v.magFilter),g.push(v.minFilter),g.push(v.anisotropy),g.push(v.internalFormat),g.push(v.format),g.push(v.type),g.push(v.generateMipmaps),g.push(v.premultiplyAlpha),g.push(v.flipY),g.push(v.unpackAlignment),g.push(v.colorSpace),g.join()}function Q(v,g){let I=n.get(v);if(v.isVideoTexture)hi(v);if(v.isRenderTargetTexture===!1&&v.isExternalTexture!==!0&&v.version>0&&I.__version!==v.version){let z=v.image;if(z===null)Pt("WebGLRenderer: Texture marked for update but no image data found.");else if(z.complete===!1)Pt("WebGLRenderer: Texture marked for update but image is incomplete");else{Nt(I,v,g);return}}else if(v.isExternalTexture)I.__webglTexture=v.sourceTexture?v.sourceTexture:null;i.bindTexture(t.TEXTURE_2D,I.__webglTexture,t.TEXTURE0+g)}function et(v,g){let I=n.get(v);if(v.isRenderTargetTexture===!1&&v.version>0&&I.__version!==v.version){Nt(I,v,g);return}else if(v.isExternalTexture)I.__webglTexture=v.sourceTexture?v.sourceTexture:null;i.bindTexture(t.TEXTURE_2D_ARRAY,I.__webglTexture,t.TEXTURE0+g)}function lt(v,g){let I=n.get(v);if(v.isRenderTargetTexture===!1&&v.version>0&&I.__version!==v.version){Nt(I,v,g);return}i.bindTexture(t.TEXTURE_3D,I.__webglTexture,t.TEXTURE0+g)}function wt(v,g){let I=n.get(v);if(v.isCubeDepthTexture!==!0&&v.version>0&&I.__version!==v.version){jt(I,v,g);return}i.bindTexture(t.TEXTURE_CUBE_MAP,I.__webglTexture,t.TEXTURE0+g)}let Mt={[Qc]:t.REPEAT,[vr]:t.CLAMP_TO_EDGE,[tu]:t.MIRRORED_REPEAT},ve={[nn]:t.NEAREST,[eu]:t.NEAREST_MIPMAP_NEAREST,[Ts]:t.NEAREST_MIPMAP_LINEAR,[je]:t.LINEAR,[br]:t.LINEAR_MIPMAP_NEAREST,[bn]:t.LINEAR_MIPMAP_LINEAR},he={[uu]:t.NEVER,[gu]:t.ALWAYS,[du]:t.LESS,[Rr]:t.LEQUAL,[fu]:t.EQUAL,[Cr]:t.GEQUAL,[pu]:t.GREATER,[mu]:t.NOTEQUAL};function Z(v,g){if(g.type===Gi&&e.has("OES_texture_float_linear")===!1&&(g.magFilter===je||g.magFilter===br||g.magFilter===Ts||g.magFilter===bn||g.minFilter===je||g.minFilter===br||g.minFilter===Ts||g.minFilter===bn))Pt("WebGLRenderer: Unable to use linear filtering with floating point textures. OES_texture_float_linear not supported on this device.");if(t.texParameteri(v,t.TEXTURE_WRAP_S,Mt[g.wrapS]),t.texParameteri(v,t.TEXTURE_WRAP_T,Mt[g.wrapT]),v===t.TEXTURE_3D||v===t.TEXTURE_2D_ARRAY)t.texParameteri(v,t.TEXTURE_WRAP_R,Mt[g.wrapR]);if(t.texParameteri(v,t.TEXTURE_MAG_FILTER,ve[g.magFilter]),t.texParameteri(v,t.TEXTURE_MIN_FILTER,ve[g.minFilter]),g.compareFunction)t.texParameteri(v,t.TEXTURE_COMPARE_MODE,t.COMPARE_REF_TO_TEXTURE),t.texParameteri(v,t.TEXTURE_COMPARE_FUNC,he[g.compareFunction]);if(e.has("EXT_texture_filter_anisotropic")===!0){if(g.magFilter===nn)return;if(g.minFilter!==Ts&&g.minFilter!==bn)return;if(g.type===Gi&&e.has("OES_texture_float_linear")===!1)return;if(g.anisotropy>1||n.get(g).__currentAnisotropy){let I=e.get("EXT_texture_filter_anisotropic");t.texParameterf(v,I.TEXTURE_MAX_ANISOTROPY_EXT,Math.min(g.anisotropy,s.getMaxAnisotropy())),n.get(g).__currentAnisotropy=g.anisotropy}}}function rt(v,g){let I=!1;if(v.__webglInit===void 0)v.__webglInit=!0,g.addEventListener("dispose",P);let z=g.source,j=p.get(z);if(j===void 0)j={},p.set(z,j);let it=O(g);if(it!==v.__cacheKey){if(j[it]===void 0)j[it]={texture:t.createTexture(),usedTimes:0},a.memory.textures++,I=!0;j[it].usedTimes++;let ht=j[v.__cacheKey];if(ht!==void 0){if(j[v.__cacheKey].usedTimes--,ht.usedTimes===0)V(g)}v.__cacheKey=it,v.__webglTexture=j[it].texture}return I}function xt(v,g,I){return Math.floor(Math.floor(v/I)/g)}function _t(v,g,I,z){let it=v.updateRanges;if(it.length===0)i.texSubImage2D(t.TEXTURE_2D,0,0,0,g.width,g.height,I,z,g.data);else{it.sort((Tt,ct)=>Tt.start-ct.start);let ht=0;for(let Tt=1;Tt<it.length;Tt++){let ct=it[ht],nt=it[Tt],It=ct.start+ct.count,Lt=xt(nt.start,g.width,4),ie=xt(ct.start,g.width,4);if(nt.start<=It+1&&Lt===ie&&xt(nt.start+nt.count-1,g.width,4)===Lt)ct.count=Math.max(ct.count,nt.start+nt.count-ct.start);else++ht,it[ht]=nt}it.length=ht+1;let H=i.getParameter(t.UNPACK_ROW_LENGTH),Y=i.getParameter(t.UNPACK_SKIP_PIXELS),mt=i.getParameter(t.UNPACK_SKIP_ROWS);i.pixelStorei(t.UNPACK_ROW_LENGTH,g.width);for(let Tt=0,ct=it.length;Tt<ct;Tt++){let nt=it[Tt],It=Math.floor(nt.start/4),Lt=Math.ceil(nt.count/4),ie=It%g.width,L=Math.floor(It/g.width),st=Lt,X=1;i.pixelStorei(t.UNPACK_SKIP_PIXELS,ie),i.pixelStorei(t.UNPACK_SKIP_ROWS,L),i.texSubImage2D(t.TEXTURE_2D,0,ie,L,st,1,I,z,g.data)}v.clearUpdateRanges(),i.pixelStorei(t.UNPACK_ROW_LENGTH,H),i.pixelStorei(t.UNPACK_SKIP_PIXELS,Y),i.pixelStorei(t.UNPACK_SKIP_ROWS,mt)}}function Nt(v,g,I){let z=t.TEXTURE_2D;if(g.isDataArrayTexture||g.isCompressedArrayTexture)z=t.TEXTURE_2D_ARRAY;if(g.isData3DTexture)z=t.TEXTURE_3D;let j=rt(v,g),it=g.source;i.bindTexture(z,v.__webglTexture,t.TEXTURE0+I);let ht=n.get(it);if(it.version!==ht.__version||j===!0){if(i.activeTexture(t.TEXTURE0+I),(typeof ImageBitmap<"u"&&g.image instanceof ImageBitmap)===!1){let X=$t.getPrimaries($t.workingColorSpace),at=g.colorSpace===En?null:$t.getPrimaries(g.colorSpace),gt=g.colorSpace===En||X===at?t.NONE:t.BROWSER_DEFAULT_WEBGL;i.pixelStorei(t.UNPACK_FLIP_Y_WEBGL,g.flipY),i.pixelStorei(t.UNPACK_PREMULTIPLY_ALPHA_WEBGL,g.premultiplyAlpha),i.pixelStorei(t.UNPACK_COLORSPACE_CONVERSION_WEBGL,gt)}i.pixelStorei(t.UNPACK_ALIGNMENT,g.unpackAlignment);let Y=m(g.image,!1,s.maxTextureSize);Y=ne(g,Y);let mt=r.convert(g.format,g.colorSpace),Tt=r.convert(g.type),ct=b(g.internalFormat,mt,Tt,g.normalized,g.colorSpace,g.isVideoTexture);Z(z,g);let nt,It=g.mipmaps,Lt=g.isVideoTexture!==!0,ie=ht.__version===void 0||j===!0,L=it.dataReady,st=T(g,Y);if(g.isDepthTexture){if(ct=E(g.format===Mn,g.type),ie)if(Lt)i.texStorage2D(t.TEXTURE_2D,1,ct,Y.width,Y.height);else i.texImage2D(t.TEXTURE_2D,0,ct,Y.width,Y.height,0,mt,Tt,null)}else if(g.isDataTexture)if(It.length>0){if(Lt&&ie)i.texStorage2D(t.TEXTURE_2D,st,ct,It[0].width,It[0].height);for(let X=0,at=It.length;X<at;X++)if(nt=It[X],Lt){if(L)i.texSubImage2D(t.TEXTURE_2D,X,0,0,nt.width,nt.height,mt,Tt,nt.data)}else i.texImage2D(t.TEXTURE_2D,X,ct,nt.width,nt.height,0,mt,Tt,nt.data);g.generateMipmaps=!1}else if(Lt){if(ie)i.texStorage2D(t.TEXTURE_2D,st,ct,Y.width,Y.height);if(L)_t(g,Y,mt,Tt)}else i.texImage2D(t.TEXTURE_2D,0,ct,Y.width,Y.height,0,mt,Tt,Y.data);else if(g.isCompressedTexture)if(g.isCompressedArrayTexture){if(Lt&&ie)i.texStorage3D(t.TEXTURE_2D_ARRAY,st,ct,It[0].width,It[0].height,Y.depth);for(let X=0,at=It.length;X<at;X++)if(nt=It[X],g.format!==Ci)if(mt!==null)if(Lt){if(L)if(g.layerUpdates.size>0){let gt=_l(nt.width,nt.height,g.format,g.type);for(let K of g.layerUpdates){let ot=nt.data.subarray(K*gt/nt.data.BYTES_PER_ELEMENT,(K+1)*gt/nt.data.BYTES_PER_ELEMENT);i.compressedTexSubImage3D(t.TEXTURE_2D_ARRAY,X,0,0,K,nt.width,nt.height,1,mt,ot)}g.clearLayerUpdates()}else i.compressedTexSubImage3D(t.TEXTURE_2D_ARRAY,X,0,0,0,nt.width,nt.height,Y.depth,mt,nt.data)}else i.compressedTexImage3D(t.TEXTURE_2D_ARRAY,X,ct,nt.width,nt.height,Y.depth,0,nt.data,0,0);else Pt("WebGLRenderer: Attempt to load unsupported compressed texture format in .uploadTexture()");else if(Lt){if(L)i.texSubImage3D(t.TEXTURE_2D_ARRAY,X,0,0,0,nt.width,nt.height,Y.depth,mt,Tt,nt.data)}else i.texImage3D(t.TEXTURE_2D_ARRAY,X,ct,nt.width,nt.height,Y.depth,0,mt,Tt,nt.data)}else{if(Lt&&ie)i.texStorage2D(t.TEXTURE_2D,st,ct,It[0].width,It[0].height);for(let X=0,at=It.length;X<at;X++)if(nt=It[X],g.format!==Ci)if(mt!==null)if(Lt){if(L)i.compressedTexSubImage2D(t.TEXTURE_2D,X,0,0,nt.width,nt.height,mt,nt.data)}else i.compressedTexImage2D(t.TEXTURE_2D,X,ct,nt.width,nt.height,0,nt.data);else Pt("WebGLRenderer: Attempt to load unsupported compressed texture format in .uploadTexture()");else if(Lt){if(L)i.texSubImage2D(t.TEXTURE_2D,X,0,0,nt.width,nt.height,mt,Tt,nt.data)}else i.texImage2D(t.TEXTURE_2D,X,ct,nt.width,nt.height,0,mt,Tt,nt.data)}else if(g.isDataArrayTexture)if(Lt){if(ie)i.texStorage3D(t.TEXTURE_2D_ARRAY,st,ct,Y.width,Y.height,Y.depth);if(L)if(g.layerUpdates.size>0){let X=_l(Y.width,Y.height,g.format,g.type);for(let at of g.layerUpdates){let gt=Y.data.subarray(at*X/Y.data.BYTES_PER_ELEMENT,(at+1)*X/Y.data.BYTES_PER_ELEMENT);i.texSubImage3D(t.TEXTURE_2D_ARRAY,0,0,0,at,Y.width,Y.height,1,mt,Tt,gt)}g.clearLayerUpdates()}else i.texSubImage3D(t.TEXTURE_2D_ARRAY,0,0,0,0,Y.width,Y.height,Y.depth,mt,Tt,Y.data)}else i.texImage3D(t.TEXTURE_2D_ARRAY,0,ct,Y.width,Y.height,Y.depth,0,mt,Tt,Y.data);else if(g.isData3DTexture)if(Lt){if(ie)i.texStorage3D(t.TEXTURE_3D,st,ct,Y.width,Y.height,Y.depth);if(L)i.texSubImage3D(t.TEXTURE_3D,0,0,0,0,Y.width,Y.height,Y.depth,mt,Tt,Y.data)}else i.texImage3D(t.TEXTURE_3D,0,ct,Y.width,Y.height,Y.depth,0,mt,Tt,Y.data);else if(g.isFramebufferTexture){if(ie)if(Lt)i.texStorage2D(t.TEXTURE_2D,st,ct,Y.width,Y.height);else{let X=Y.width,at=Y.height;for(let gt=0;gt<st;gt++)i.texImage2D(t.TEXTURE_2D,gt,ct,X,at,0,mt,Tt,null),X>>=1,at>>=1}}else if(g.isHTMLTexture){if("texElementImage2D"in t){let X=t.canvas;if(!X.hasAttribute("layoutsubtree"))X.setAttribute("layoutsubtree","true");if(Y.parentNode!==X){X.appendChild(Y),d.add(g),X.onpaint=(at)=>{let gt=at.changedElements;for(let K of d)if(gt.includes(K.image))K.needsUpdate=!0},X.requestPaint();return}if(t.texElementImage2D.length===3)t.texElementImage2D(t.TEXTURE_2D,t.RGBA8,Y);else{let{RGBA:gt,RGBA:K,UNSIGNED_BYTE:ot}=t;t.texElementImage2D(t.TEXTURE_2D,0,gt,K,ot,Y)}t.texParameteri(t.TEXTURE_2D,t.TEXTURE_MIN_FILTER,t.LINEAR),t.texParameteri(t.TEXTURE_2D,t.TEXTURE_WRAP_S,t.CLAMP_TO_EDGE),t.texParameteri(t.TEXTURE_2D,t.TEXTURE_WRAP_T,t.CLAMP_TO_EDGE)}}else if(It.length>0){if(Lt&&ie){let X=xe(It[0]);i.texStorage2D(t.TEXTURE_2D,st,ct,X.width,X.height)}for(let X=0,at=It.length;X<at;X++)if(nt=It[X],Lt){if(L)i.texSubImage2D(t.TEXTURE_2D,X,0,0,mt,Tt,nt)}else i.texImage2D(t.TEXTURE_2D,X,ct,mt,Tt,nt);g.generateMipmaps=!1}else if(Lt){if(ie){let X=xe(Y);i.texStorage2D(t.TEXTURE_2D,st,ct,X.width,X.height)}if(L)i.texSubImage2D(t.TEXTURE_2D,0,0,0,mt,Tt,Y)}else i.texImage2D(t.TEXTURE_2D,0,ct,mt,Tt,Y);if(f(g))R(z);if(ht.__version=it.version,g.onUpdate)g.onUpdate(g)}v.__version=g.version}function jt(v,g,I){if(g.image.length!==6)return;let z=rt(v,g),j=g.source;i.bindTexture(t.TEXTURE_CUBE_MAP,v.__webglTexture,t.TEXTURE0+I);let it=n.get(j);if(j.version!==it.__version||z===!0){i.activeTexture(t.TEXTURE0+I);let ht=$t.getPrimaries($t.workingColorSpace),H=g.colorSpace===En?null:$t.getPrimaries(g.colorSpace),Y=g.colorSpace===En||ht===H?t.NONE:t.BROWSER_DEFAULT_WEBGL;i.pixelStorei(t.UNPACK_FLIP_Y_WEBGL,g.flipY),i.pixelStorei(t.UNPACK_PREMULTIPLY_ALPHA_WEBGL,g.premultiplyAlpha),i.pixelStorei(t.UNPACK_ALIGNMENT,g.unpackAlignment),i.pixelStorei(t.UNPACK_COLORSPACE_CONVERSION_WEBGL,Y);let mt=g.isCompressedTexture||g.image[0].isCompressedTexture,Tt=g.image[0]&&g.image[0].isDataTexture,ct=[];for(let K=0;K<6;K++){if(!mt&&!Tt)ct[K]=m(g.image[K],!0,s.maxCubemapSize);else ct[K]=Tt?g.image[K].image:g.image[K];ct[K]=ne(g,ct[K])}let nt=ct[0],It=r.convert(g.format,g.colorSpace),Lt=r.convert(g.type),ie=b(g.internalFormat,It,Lt,g.normalized,g.colorSpace),L=g.isVideoTexture!==!0,st=it.__version===void 0||z===!0,X=j.dataReady,at=T(g,nt);Z(t.TEXTURE_CUBE_MAP,g);let gt;if(mt){if(L&&st)i.texStorage2D(t.TEXTURE_CUBE_MAP,at,ie,nt.width,nt.height);for(let K=0;K<6;K++){gt=ct[K].mipmaps;for(let ot=0;ot<gt.length;ot++){let Bt=gt[ot];if(g.format!==Ci)if(It!==null)if(L){if(X)i.compressedTexSubImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot,0,0,Bt.width,Bt.height,It,Bt.data)}else i.compressedTexImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot,ie,Bt.width,Bt.height,0,Bt.data);else Pt("WebGLRenderer: Attempt to load unsupported compressed texture format in .setTextureCube()");else if(L){if(X)i.texSubImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot,0,0,Bt.width,Bt.height,It,Lt,Bt.data)}else i.texImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot,ie,Bt.width,Bt.height,0,It,Lt,Bt.data)}}}else{if(gt=g.mipmaps,L&&st){if(gt.length>0)at++;let K=xe(ct[0]);i.texStorage2D(t.TEXTURE_CUBE_MAP,at,ie,K.width,K.height)}for(let K=0;K<6;K++)if(Tt){if(L){if(X)i.texSubImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,0,0,0,ct[K].width,ct[K].height,It,Lt,ct[K].data)}else i.texImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,0,ie,ct[K].width,ct[K].height,0,It,Lt,ct[K].data);for(let ot=0;ot<gt.length;ot++){let be=gt[ot].image[K].image;if(L){if(X)i.texSubImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot+1,0,0,be.width,be.height,It,Lt,be.data)}else i.texImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot+1,ie,be.width,be.height,0,It,Lt,be.data)}}else{if(L){if(X)i.texSubImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,0,0,0,It,Lt,ct[K])}else i.texImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,0,ie,It,Lt,ct[K]);for(let ot=0;ot<gt.length;ot++){let Bt=gt[ot];if(L){if(X)i.texSubImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot+1,0,0,It,Lt,Bt.image[K])}else i.texImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+K,ot+1,ie,It,Lt,Bt.image[K])}}}if(f(g))R(t.TEXTURE_CUBE_MAP);if(it.__version=j.version,g.onUpdate)g.onUpdate(g)}v.__version=g.version}function qt(v,g,I,z,j,it){let ht=r.convert(I.format,I.colorSpace),H=r.convert(I.type),Y=b(I.internalFormat,ht,H,I.normalized,I.colorSpace),mt=n.get(g),Tt=n.get(I);if(Tt.__renderTarget=g,!mt.__hasExternalTextures){let ct=Math.max(1,g.width>>it),nt=Math.max(1,g.height>>it);if(j===t.TEXTURE_3D||j===t.TEXTURE_2D_ARRAY)i.texImage3D(j,it,Y,ct,nt,g.depth,0,ht,H,null);else i.texImage2D(j,it,Y,ct,nt,0,ht,H,null)}if(i.bindFramebuffer(t.FRAMEBUFFER,v),N(g))o.framebufferTexture2DMultisampleEXT(t.FRAMEBUFFER,z,j,Tt.__webglTexture,0,Pe(g));else if(j===t.TEXTURE_2D||j>=t.TEXTURE_CUBE_MAP_POSITIVE_X&&j<=t.TEXTURE_CUBE_MAP_NEGATIVE_Z)t.framebufferTexture2D(t.FRAMEBUFFER,z,j,Tt.__webglTexture,it);i.bindFramebuffer(t.FRAMEBUFFER,null)}function Yt(v,g,I){if(t.bindRenderbuffer(t.RENDERBUFFER,v),g.depthBuffer){let z=g.depthTexture,j=z&&z.isDepthTexture?z.type:null,it=E(g.stencilBuffer,j),ht=g.stencilBuffer?t.DEPTH_STENCIL_ATTACHMENT:t.DEPTH_ATTACHMENT;if(N(g))o.renderbufferStorageMultisampleEXT(t.RENDERBUFFER,Pe(g),it,g.width,g.height);else if(I)t.renderbufferStorageMultisample(t.RENDERBUFFER,Pe(g),it,g.width,g.height);else t.renderbufferStorage(t.RENDERBUFFER,it,g.width,g.height);t.framebufferRenderbuffer(t.FRAMEBUFFER,ht,t.RENDERBUFFER,v)}else{let z=g.textures;for(let j=0;j<z.length;j++){let it=z[j],ht=r.convert(it.format,it.colorSpace),H=r.convert(it.type),Y=b(it.internalFormat,ht,H,it.normalized,it.colorSpace);if(N(g))o.renderbufferStorageMultisampleEXT(t.RENDERBUFFER,Pe(g),Y,g.width,g.height);else if(I)t.renderbufferStorageMultisample(t.RENDERBUFFER,Pe(g),Y,g.width,g.height);else t.renderbufferStorage(t.RENDERBUFFER,Y,g.width,g.height)}}t.bindRenderbuffer(t.RENDERBUFFER,null)}function fe(v,g,I){let z=g.isWebGLCubeRenderTarget===!0;if(i.bindFramebuffer(t.FRAMEBUFFER,v),!(g.depthTexture&&g.depthTexture.isDepthTexture))throw Error("THREE.WebGLTextures: renderTarget.depthTexture must be an instance of THREE.DepthTexture.");let j=n.get(g.depthTexture);if(j.__renderTarget=g,!j.__webglTexture||g.depthTexture.image.width!==g.width||g.depthTexture.image.height!==g.height)g.depthTexture.image.width=g.width,g.depthTexture.image.height=g.height,g.depthTexture.needsUpdate=!0;if(z){if(j.__webglInit===void 0)j.__webglInit=!0,g.depthTexture.addEventListener("dispose",P);if(j.__webglTexture===void 0){j.__webglTexture=t.createTexture(),i.bindTexture(t.TEXTURE_CUBE_MAP,j.__webglTexture),Z(t.TEXTURE_CUBE_MAP,g.depthTexture);let mt=r.convert(g.depthTexture.format),Tt=r.convert(g.depthTexture.type),ct;if(g.depthTexture.format===Sn)ct=t.DEPTH_COMPONENT24;else if(g.depthTexture.format===Mn)ct=t.DEPTH24_STENCIL8;for(let nt=0;nt<6;nt++)t.texImage2D(t.TEXTURE_CUBE_MAP_POSITIVE_X+nt,0,ct,g.width,g.height,0,mt,Tt,null)}}else Q(g.depthTexture,0);let it=j.__webglTexture,ht=Pe(g),H=z?t.TEXTURE_CUBE_MAP_POSITIVE_X+I:t.TEXTURE_2D,Y=g.depthTexture.format===Mn?t.DEPTH_STENCIL_ATTACHMENT:t.DEPTH_ATTACHMENT;if(g.depthTexture.format===Sn)if(N(g))o.framebufferTexture2DMultisampleEXT(t.FRAMEBUFFER,Y,H,it,0,ht);else t.framebufferTexture2D(t.FRAMEBUFFER,Y,H,it,0);else if(g.depthTexture.format===Mn)if(N(g))o.framebufferTexture2DMultisampleEXT(t.FRAMEBUFFER,Y,H,it,0,ht);else t.framebufferTexture2D(t.FRAMEBUFFER,Y,H,it,0);else throw Error("THREE.WebGLTextures: Unknown depthTexture format.")}function Qt(v){let g=n.get(v),I=v.isWebGLCubeRenderTarget===!0;if(g.__boundDepthTexture!==v.depthTexture){let z=v.depthTexture;if(g.__depthDisposeCallback)g.__depthDisposeCallback();if(z){let j=()=>{delete g.__boundDepthTexture,delete g.__depthDisposeCallback,z.removeEventListener("dispose",j)};z.addEventListener("dispose",j),g.__depthDisposeCallback=j}g.__boundDepthTexture=z}if(v.depthTexture&&!g.__autoAllocateDepthBuffer)if(I)for(let z=0;z<6;z++)fe(g.__webglFramebuffer[z],v,z);else{let z=v.texture.mipmaps;if(z&&z.length>0)fe(g.__webglFramebuffer[0],v,0);else fe(g.__webglFramebuffer,v,0)}else if(I){g.__webglDepthbuffer=[];for(let z=0;z<6;z++)if(i.bindFramebuffer(t.FRAMEBUFFER,g.__webglFramebuffer[z]),g.__webglDepthbuffer[z]===void 0)g.__webglDepthbuffer[z]=t.createRenderbuffer(),Yt(g.__webglDepthbuffer[z],v,!1);else{let j=v.stencilBuffer?t.DEPTH_STENCIL_ATTACHMENT:t.DEPTH_ATTACHMENT,it=g.__webglDepthbuffer[z];t.bindRenderbuffer(t.RENDERBUFFER,it),t.framebufferRenderbuffer(t.FRAMEBUFFER,j,t.RENDERBUFFER,it)}}else{let z=v.texture.mipmaps;if(z&&z.length>0)i.bindFramebuffer(t.FRAMEBUFFER,g.__webglFramebuffer[0]);else i.bindFramebuffer(t.FRAMEBUFFER,g.__webglFramebuffer);if(g.__webglDepthbuffer===void 0)g.__webglDepthbuffer=t.createRenderbuffer(),Yt(g.__webglDepthbuffer,v,!1);else{let j=v.stencilBuffer?t.DEPTH_STENCIL_ATTACHMENT:t.DEPTH_ATTACHMENT,it=g.__webglDepthbuffer;t.bindRenderbuffer(t.RENDERBUFFER,it),t.framebufferRenderbuffer(t.FRAMEBUFFER,j,t.RENDERBUFFER,it)}}i.bindFramebuffer(t.FRAMEBUFFER,null)}function Zt(v,g,I){let z=n.get(v);if(g!==void 0)qt(z.__webglFramebuffer,v,v.texture,t.COLOR_ATTACHMENT0,t.TEXTURE_2D,0);if(I!==void 0)Qt(v)}function De(v){let g=v.texture,I=n.get(v),z=n.get(g);v.addEventListener("dispose",x);let j=v.textures,it=v.isWebGLCubeRenderTarget===!0,ht=j.length>1;if(!ht){if(z.__webglTexture===void 0)z.__webglTexture=t.createTexture();z.__version=g.version,a.memory.textures++}if(it){I.__webglFramebuffer=[];for(let H=0;H<6;H++)if(g.mipmaps&&g.mipmaps.length>0){I.__webglFramebuffer[H]=[];for(let Y=0;Y<g.mipmaps.length;Y++)I.__webglFramebuffer[H][Y]=t.createFramebuffer()}else I.__webglFramebuffer[H]=t.createFramebuffer()}else{if(g.mipmaps&&g.mipmaps.length>0){I.__webglFramebuffer=[];for(let H=0;H<g.mipmaps.length;H++)I.__webglFramebuffer[H]=t.createFramebuffer()}else I.__webglFramebuffer=t.createFramebuffer();if(ht)for(let H=0,Y=j.length;H<Y;H++){let mt=n.get(j[H]);if(mt.__webglTexture===void 0)mt.__webglTexture=t.createTexture(),a.memory.textures++}if(v.samples>0&&N(v)===!1){I.__webglMultisampledFramebuffer=t.createFramebuffer(),I.__webglColorRenderbuffer=[],i.bindFramebuffer(t.FRAMEBUFFER,I.__webglMultisampledFramebuffer);for(let H=0;H<j.length;H++){let Y=j[H];I.__webglColorRenderbuffer[H]=t.createRenderbuffer(),t.bindRenderbuffer(t.RENDERBUFFER,I.__webglColorRenderbuffer[H]);let mt=r.convert(Y.format,Y.colorSpace),Tt=r.convert(Y.type),ct=b(Y.internalFormat,mt,Tt,Y.normalized,Y.colorSpace,v.isXRRenderTarget===!0),nt=Pe(v);t.renderbufferStorageMultisample(t.RENDERBUFFER,nt,ct,v.width,v.height),t.framebufferRenderbuffer(t.FRAMEBUFFER,t.COLOR_ATTACHMENT0+H,t.RENDERBUFFER,I.__webglColorRenderbuffer[H])}if(t.bindRenderbuffer(t.RENDERBUFFER,null),v.depthBuffer)I.__webglDepthRenderbuffer=t.createRenderbuffer(),Yt(I.__webglDepthRenderbuffer,v,!0);i.bindFramebuffer(t.FRAMEBUFFER,null)}}if(it){i.bindTexture(t.TEXTURE_CUBE_MAP,z.__webglTexture),Z(t.TEXTURE_CUBE_MAP,g);for(let H=0;H<6;H++)if(g.mipmaps&&g.mipmaps.length>0)for(let Y=0;Y<g.mipmaps.length;Y++)qt(I.__webglFramebuffer[H][Y],v,g,t.COLOR_ATTACHMENT0,t.TEXTURE_CUBE_MAP_POSITIVE_X+H,Y);else qt(I.__webglFramebuffer[H],v,g,t.COLOR_ATTACHMENT0,t.TEXTURE_CUBE_MAP_POSITIVE_X+H,0);if(f(g))R(t.TEXTURE_CUBE_MAP);i.unbindTexture()}else if(ht){for(let H=0,Y=j.length;H<Y;H++){let mt=j[H],Tt=n.get(mt),ct=t.TEXTURE_2D;if(v.isWebGL3DRenderTarget||v.isWebGLArrayRenderTarget)ct=v.isWebGL3DRenderTarget?t.TEXTURE_3D:t.TEXTURE_2D_ARRAY;if(i.bindTexture(ct,Tt.__webglTexture),Z(ct,mt),qt(I.__webglFramebuffer,v,mt,t.COLOR_ATTACHMENT0+H,ct,0),f(mt))R(ct)}i.unbindTexture()}else{let H=t.TEXTURE_2D;if(v.isWebGL3DRenderTarget||v.isWebGLArrayRenderTarget)H=v.isWebGL3DRenderTarget?t.TEXTURE_3D:t.TEXTURE_2D_ARRAY;if(i.bindTexture(H,z.__webglTexture),Z(H,g),g.mipmaps&&g.mipmaps.length>0)for(let Y=0;Y<g.mipmaps.length;Y++)qt(I.__webglFramebuffer[Y],v,g,t.COLOR_ATTACHMENT0,H,Y);else qt(I.__webglFramebuffer,v,g,t.COLOR_ATTACHMENT0,H,0);if(f(g))R(H);i.unbindTexture()}if(v.depthBuffer)Qt(v)}function li(v){let g=v.textures;for(let I=0,z=g.length;I<z;I++){let j=g[I];if(f(j)){let it=A(v),ht=n.get(j).__webglTexture;i.bindTexture(it,ht),R(it),i.unbindTexture()}}}let ge=[],Be=[];function Ue(v){if(v.samples>0){if(N(v)===!1){let{textures:g,width:I,height:z}=v,j=t.COLOR_BUFFER_BIT,it=v.stencilBuffer?t.DEPTH_STENCIL_ATTACHMENT:t.DEPTH_ATTACHMENT,ht=n.get(v),H=g.length>1;if(H)for(let mt=0;mt<g.length;mt++)i.bindFramebuffer(t.FRAMEBUFFER,ht.__webglMultisampledFramebuffer),t.framebufferRenderbuffer(t.FRAMEBUFFER,t.COLOR_ATTACHMENT0+mt,t.RENDERBUFFER,null),i.bindFramebuffer(t.FRAMEBUFFER,ht.__webglFramebuffer),t.framebufferTexture2D(t.DRAW_FRAMEBUFFER,t.COLOR_ATTACHMENT0+mt,t.TEXTURE_2D,null,0);i.bindFramebuffer(t.READ_FRAMEBUFFER,ht.__webglMultisampledFramebuffer);let Y=v.texture.mipmaps;if(Y&&Y.length>0)i.bindFramebuffer(t.DRAW_FRAMEBUFFER,ht.__webglFramebuffer[0]);else i.bindFramebuffer(t.DRAW_FRAMEBUFFER,ht.__webglFramebuffer);for(let mt=0;mt<g.length;mt++){if(v.resolveDepthBuffer){if(v.depthBuffer)j|=t.DEPTH_BUFFER_BIT;if(v.stencilBuffer&&v.resolveStencilBuffer)j|=t.STENCIL_BUFFER_BIT}if(H){t.framebufferRenderbuffer(t.READ_FRAMEBUFFER,t.COLOR_ATTACHMENT0,t.RENDERBUFFER,ht.__webglColorRenderbuffer[mt]);let Tt=n.get(g[mt]).__webglTexture;t.framebufferTexture2D(t.DRAW_FRAMEBUFFER,t.COLOR_ATTACHMENT0,t.TEXTURE_2D,Tt,0)}if(t.blitFramebuffer(0,0,I,z,0,0,I,z,j,t.NEAREST),l===!0){if(ge.length=0,Be.length=0,ge.push(t.COLOR_ATTACHMENT0+mt),v.depthBuffer&&v.resolveDepthBuffer===!1)ge.push(it),Be.push(it),t.invalidateFramebuffer(t.DRAW_FRAMEBUFFER,Be);t.invalidateFramebuffer(t.READ_FRAMEBUFFER,ge)}}if(i.bindFramebuffer(t.READ_FRAMEBUFFER,null),i.bindFramebuffer(t.DRAW_FRAMEBUFFER,null),H)for(let mt=0;mt<g.length;mt++){i.bindFramebuffer(t.FRAMEBUFFER,ht.__webglMultisampledFramebuffer),t.framebufferRenderbuffer(t.FRAMEBUFFER,t.COLOR_ATTACHMENT0+mt,t.RENDERBUFFER,ht.__webglColorRenderbuffer[mt]);let Tt=n.get(g[mt]).__webglTexture;i.bindFramebuffer(t.FRAMEBUFFER,ht.__webglFramebuffer),t.framebufferTexture2D(t.DRAW_FRAMEBUFFER,t.COLOR_ATTACHMENT0+mt,t.TEXTURE_2D,Tt,0)}i.bindFramebuffer(t.DRAW_FRAMEBUFFER,ht.__webglMultisampledFramebuffer)}else if(v.depthBuffer&&v.resolveDepthBuffer===!1&&l){let g=v.stencilBuffer?t.DEPTH_STENCIL_ATTACHMENT:t.DEPTH_ATTACHMENT;t.invalidateFramebuffer(t.DRAW_FRAMEBUFFER,[g])}}}function Pe(v){return Math.min(s.maxSamples,v.samples)}function N(v){let g=n.get(v);return v.samples>0&&e.has("WEBGL_multisampled_render_to_texture")===!0&&g.__useRenderToTexture!==!1}function hi(v){let g=a.render.frame;if(u.get(v)!==g)u.set(v,g),v.update()}function ne(v,g){let{colorSpace:I,format:z,type:j}=v;if(v.isCompressedTexture===!0||v.isVideoTexture===!0)return g;if(I!==Vo&&I!==En)if($t.getTransfer(I)===de){if(z!==Ci||j!==Mi)Pt("WebGLTextures: sRGB encoded textures have to use RGBAFormat and UnsignedByteType.")}else Dt("WebGLTextures: Unsupported texture color space:",I);return g}function xe(v){if(typeof HTMLImageElement<"u"&&v instanceof HTMLImageElement)h.width=v.naturalWidth||v.width,h.height=v.naturalHeight||v.height;else if(typeof VideoFrame<"u"&&v instanceof VideoFrame)h.width=v.displayWidth,h.height=v.displayHeight;else h.width=v.width,h.height=v.height;return h}this.allocateTextureUnit=W,this.resetTextureUnits=J,this.getTextureUnits=k,this.setTextureUnits=q,this.setTexture2D=Q,this.setTexture2DArray=et,this.setTexture3D=lt,this.setTextureCube=wt,this.rebindTextures=Zt,this.setupRenderTarget=De,this.updateRenderTargetMipmap=li,this.updateMultisampleRenderTarget=Ue,this.setupDepthRenderbuffer=Qt,this.setupFrameBufferTexture=qt,this.useMultisampledRTT=N,this.isReversedDepthBuffer=function(){return i.buffers.depth.getReversed()}}function t_(t,e){function i(n,s=En){let r,a=$t.getTransfer(s);if(n===Mi)return t.UNSIGNED_BYTE;if(n===ao)return t.UNSIGNED_SHORT_4_4_4_4;if(n===oo)return t.UNSIGNED_SHORT_5_5_5_1;if(n===su)return t.UNSIGNED_INT_5_9_9_9_REV;if(n===ru)return t.UNSIGNED_INT_10F_11F_11F_REV;if(n===iu)return t.BYTE;if(n===nu)return t.SHORT;if(n===As)return t.UNSIGNED_SHORT;if(n===ro)return t.INT;if(n===sn)return t.UNSIGNED_INT;if(n===Gi)return t.FLOAT;if(n===Hi)return t.HALF_FLOAT;if(n===au)return t.ALPHA;if(n===ou)return t.RGB;if(n===Ci)return t.RGBA;if(n===Sn)return t.DEPTH_COMPONENT;if(n===Mn)return t.DEPTH_STENCIL;if(n===lu)return t.RED;if(n===lo)return t.RED_INTEGER;if(n===wn)return t.RG;if(n===ho)return t.RG_INTEGER;if(n===co)return t.RGBA_INTEGER;if(n===Sr||n===Mr||n===wr||n===Er)if(a===de)if(r=e.get("WEBGL_compressed_texture_s3tc_srgb"),r!==null){if(n===Sr)return r.COMPRESSED_SRGB_S3TC_DXT1_EXT;if(n===Mr)return r.COMPRESSED_SRGB_ALPHA_S3TC_DXT1_EXT;if(n===wr)return r.COMPRESSED_SRGB_ALPHA_S3TC_DXT3_EXT;if(n===Er)return r.COMPRESSED_SRGB_ALPHA_S3TC_DXT5_EXT}else return null;else if(r=e.get("WEBGL_compressed_texture_s3tc"),r!==null){if(n===Sr)return r.COMPRESSED_RGB_S3TC_DXT1_EXT;if(n===Mr)return r.COMPRESSED_RGBA_S3TC_DXT1_EXT;if(n===wr)return r.COMPRESSED_RGBA_S3TC_DXT3_EXT;if(n===Er)return r.COMPRESSED_RGBA_S3TC_DXT5_EXT}else return null;if(n===uo||n===fo||n===po||n===mo)if(r=e.get("WEBGL_compressed_texture_pvrtc"),r!==null){if(n===uo)return r.COMPRESSED_RGB_PVRTC_4BPPV1_IMG;if(n===fo)return r.COMPRESSED_RGB_PVRTC_2BPPV1_IMG;if(n===po)return r.COMPRESSED_RGBA_PVRTC_4BPPV1_IMG;if(n===mo)return r.COMPRESSED_RGBA_PVRTC_2BPPV1_IMG}else return null;if(n===go||n===xo||n===_o||n===yo||n===vo||n===Tr||n===bo)if(r=e.get("WEBGL_compressed_texture_etc"),r!==null){if(n===go||n===xo)return a===de?r.COMPRESSED_SRGB8_ETC2:r.COMPRESSED_RGB8_ETC2;if(n===_o)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ETC2_EAC:r.COMPRESSED_RGBA8_ETC2_EAC;if(n===yo)return r.COMPRESSED_R11_EAC;if(n===vo)return r.COMPRESSED_SIGNED_R11_EAC;if(n===Tr)return r.COMPRESSED_RG11_EAC;if(n===bo)return r.COMPRESSED_SIGNED_RG11_EAC}else return null;if(n===So||n===Mo||n===wo||n===Eo||n===To||n===Ao||n===Ro||n===Co||n===Po||n===Io||n===Lo||n===No||n===Do||n===Uo)if(r=e.get("WEBGL_compressed_texture_astc"),r!==null){if(n===So)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_4x4_KHR:r.COMPRESSED_RGBA_ASTC_4x4_KHR;if(n===Mo)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_5x4_KHR:r.COMPRESSED_RGBA_ASTC_5x4_KHR;if(n===wo)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_5x5_KHR:r.COMPRESSED_RGBA_ASTC_5x5_KHR;if(n===Eo)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_6x5_KHR:r.COMPRESSED_RGBA_ASTC_6x5_KHR;if(n===To)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_6x6_KHR:r.COMPRESSED_RGBA_ASTC_6x6_KHR;if(n===Ao)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_8x5_KHR:r.COMPRESSED_RGBA_ASTC_8x5_KHR;if(n===Ro)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_8x6_KHR:r.COMPRESSED_RGBA_ASTC_8x6_KHR;if(n===Co)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_8x8_KHR:r.COMPRESSED_RGBA_ASTC_8x8_KHR;if(n===Po)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_10x5_KHR:r.COMPRESSED_RGBA_ASTC_10x5_KHR;if(n===Io)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_10x6_KHR:r.COMPRESSED_RGBA_ASTC_10x6_KHR;if(n===Lo)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_10x8_KHR:r.COMPRESSED_RGBA_ASTC_10x8_KHR;if(n===No)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_10x10_KHR:r.COMPRESSED_RGBA_ASTC_10x10_KHR;if(n===Do)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_12x10_KHR:r.COMPRESSED_RGBA_ASTC_12x10_KHR;if(n===Uo)return a===de?r.COMPRESSED_SRGB8_ALPHA8_ASTC_12x12_KHR:r.COMPRESSED_RGBA_ASTC_12x12_KHR}else return null;if(n===Fo||n===Oo||n===Bo)if(r=e.get("EXT_texture_compression_bptc"),r!==null){if(n===Fo)return a===de?r.COMPRESSED_SRGB_ALPHA_BPTC_UNORM_EXT:r.COMPRESSED_RGBA_BPTC_UNORM_EXT;if(n===Oo)return r.COMPRESSED_RGB_BPTC_SIGNED_FLOAT_EXT;if(n===Bo)return r.COMPRESSED_RGB_BPTC_UNSIGNED_FLOAT_EXT}else return null;if(n===zo||n===ko||n===Ar||n===Go)if(r=e.get("EXT_texture_compression_rgtc"),r!==null){if(n===zo)return r.COMPRESSED_RED_RGTC1_EXT;if(n===ko)return r.COMPRESSED_SIGNED_RED_RGTC1_EXT;if(n===Ar)return r.COMPRESSED_RED_GREEN_RGTC2_EXT;if(n===Go)return r.COMPRESSED_SIGNED_RED_GREEN_RGTC2_EXT}else return null;if(n===ts)return t.UNSIGNED_INT_24_8;return t[n]!==void 0?t[n]:null}return{convert:i}}var e_=`
void main() {

	gl_Position = vec4( position, 1.0 );

}`,i_=`
uniform sampler2DArray depthColor;
uniform float depthWidth;
uniform float depthHeight;

void main() {

	vec2 coord = vec2( gl_FragCoord.x / depthWidth, gl_FragCoord.y / depthHeight );

	if ( coord.x >= 1.0 ) {

		gl_FragDepth = texture( depthColor, vec3( coord.x - 1.0, coord.y, 1 ) ).r;

	} else {

		gl_FragDepth = texture( depthColor, vec3( coord.x, coord.y, 0 ) ).r;

	}

}`;class sd{constructor(){this.texture=null,this.mesh=null,this.depthNear=0,this.depthFar=0}init(t,e){if(this.texture===null){let i=new Gr(t.texture);if(t.depthNear!==e.depthNear||t.depthFar!==e.depthFar)this.depthNear=t.depthNear,this.depthFar=t.depthFar;this.texture=i}}getMesh(t){if(this.texture!==null){if(this.mesh===null){let e=t.cameras[0].viewport,i=new Oe({vertexShader:e_,fragmentShader:i_,uniforms:{depthColor:{value:this.texture},depthWidth:{value:e.z},depthHeight:{value:e.w}}});this.mesh=new Ae(new Tn(20,20),i)}}return this.mesh}reset(){this.texture=null,this.mesh=null}getDepthTexture(){return this.texture}}class rd extends Vi{constructor(t,e){super();let i=this,n=null,s=1,r=null,a="local-floor",o=1,l=null,h=null,u=null,d=null,c=null,p=null,y=typeof XRWebGLBinding<"u",M=new sd,m={},f=e.getContextAttributes(),R=null,A=null,b=[],E=[],T=new Ft,P=null,x=new Ze;x.viewport=new ee;let S=new Ze;S.viewport=new ee;let V=[x,S],C=new pl,G=null,J=null;this.cameraAutoUpdate=!0,this.enabled=!1,this.isPresenting=!1,this.getController=function(Z){let rt=b[Z];if(rt===void 0)rt=new Cs,b[Z]=rt;return rt.getTargetRaySpace()},this.getControllerGrip=function(Z){let rt=b[Z];if(rt===void 0)rt=new Cs,b[Z]=rt;return rt.getGripSpace()},this.getHand=function(Z){let rt=b[Z];if(rt===void 0)rt=new Cs,b[Z]=rt;return rt.getHandSpace()};function k(Z){let rt=E.indexOf(Z.inputSource);if(rt===-1)return;let xt=b[rt];if(xt!==void 0)xt.update(Z.inputSource,Z.frame,l||r),xt.dispatchEvent({type:Z.type,data:Z.inputSource})}function q(){n.removeEventListener("select",k),n.removeEventListener("selectstart",k),n.removeEventListener("selectend",k),n.removeEventListener("squeeze",k),n.removeEventListener("squeezestart",k),n.removeEventListener("squeezeend",k),n.removeEventListener("end",q),n.removeEventListener("inputsourceschange",W);for(let Z=0;Z<b.length;Z++){let rt=E[Z];if(rt===null)continue;E[Z]=null,b[Z].disconnect(rt)}G=null,J=null,M.reset();for(let Z in m)delete m[Z];t.setRenderTarget(R),c=null,d=null,u=null,n=null,A=null,he.stop(),i.isPresenting=!1,t.setPixelRatio(P),t.setSize(T.width,T.height,!1),i.dispatchEvent({type:"sessionend"})}this.setFramebufferScaleFactor=function(Z){if(s=Z,i.isPresenting===!0)Pt("WebXRManager: Cannot change framebuffer scale while presenting.")},this.setReferenceSpaceType=function(Z){if(a=Z,i.isPresenting===!0)Pt("WebXRManager: Cannot change reference space type while presenting.")},this.getReferenceSpace=function(){return l||r},this.setReferenceSpace=function(Z){l=Z},this.getBaseLayer=function(){return d!==null?d:c},this.getBinding=function(){if(u===null&&y)u=new XRWebGLBinding(n,e);return u},this.getFrame=function(){return p},this.getSession=function(){return n},this.setSession=async function(Z){if(n=Z,n!==null){if(R=t.getRenderTarget(),n.addEventListener("select",k),n.addEventListener("selectstart",k),n.addEventListener("selectend",k),n.addEventListener("squeeze",k),n.addEventListener("squeezestart",k),n.addEventListener("squeezeend",k),n.addEventListener("end",q),n.addEventListener("inputsourceschange",W),f.xrCompatible!==!0)await e.makeXRCompatible();if(P=t.getPixelRatio(),t.getSize(T),!(y&&("createProjectionLayer"in XRWebGLBinding.prototype))){let xt={antialias:f.antialias,alpha:!0,depth:f.depth,stencil:f.stencil,framebufferScaleFactor:s};c=new XRWebGLLayer(n,e,xt),n.updateRenderState({baseLayer:c}),t.setPixelRatio(1),t.setSize(c.framebufferWidth,c.framebufferHeight,!1),A=new pi(c.framebufferWidth,c.framebufferHeight,{format:Ci,type:Mi,colorSpace:t.outputColorSpace,stencilBuffer:f.stencil,resolveDepthBuffer:c.ignoreDepthValues===!1,resolveStencilBuffer:c.ignoreDepthValues===!1})}else{let xt=null,_t=null,Nt=null;if(f.depth)Nt=f.stencil?e.DEPTH24_STENCIL8:e.DEPTH_COMPONENT24,xt=f.stencil?Mn:Sn,_t=f.stencil?ts:sn;let jt={colorFormat:e.RGBA8,depthFormat:Nt,scaleFactor:s};u=this.getBinding(),d=u.createProjectionLayer(jt),n.updateRenderState({layers:[d]}),t.setPixelRatio(1),t.setSize(d.textureWidth,d.textureHeight,!1),A=new pi(d.textureWidth,d.textureHeight,{format:Ci,type:Mi,depthTexture:new an(d.textureWidth,d.textureHeight,_t,void 0,void 0,void 0,void 0,void 0,void 0,xt),stencilBuffer:f.stencil,colorSpace:t.outputColorSpace,samples:f.antialias?4:0,resolveDepthBuffer:d.ignoreDepthValues===!1,resolveStencilBuffer:d.ignoreDepthValues===!1})}A.isXRRenderTarget=!0,this.setFoveation(o),l=null,r=await n.requestReferenceSpace(a),he.setContext(n),he.start(),i.isPresenting=!0,i.dispatchEvent({type:"sessionstart"})}},this.getEnvironmentBlendMode=function(){if(n!==null)return n.environmentBlendMode},this.getDepthTexture=function(){return M.getDepthTexture()};function W(Z){for(let rt=0;rt<Z.removed.length;rt++){let xt=Z.removed[rt],_t=E.indexOf(xt);if(_t>=0)E[_t]=null,b[_t].disconnect(xt)}for(let rt=0;rt<Z.added.length;rt++){let xt=Z.added[rt],_t=E.indexOf(xt);if(_t===-1){for(let jt=0;jt<b.length;jt++)if(jt>=E.length){E.push(xt),_t=jt;break}else if(E[jt]===null){E[jt]=xt,_t=jt;break}if(_t===-1)break}let Nt=b[_t];if(Nt)Nt.connect(xt)}}let O=new w,Q=new w;function et(Z,rt,xt){O.setFromMatrixPosition(rt.matrixWorld),Q.setFromMatrixPosition(xt.matrixWorld);let _t=O.distanceTo(Q),Nt=rt.projectionMatrix.elements,jt=xt.projectionMatrix.elements,qt=Nt[14]/(Nt[10]-1),Yt=Nt[14]/(Nt[10]+1),fe=(Nt[9]+1)/Nt[5],Qt=(Nt[9]-1)/Nt[5],Zt=(Nt[8]-1)/Nt[0],De=(jt[8]+1)/jt[0],li=qt*Zt,ge=qt*De,Be=_t/(-Zt+De),Ue=Be*-Zt;if(rt.matrixWorld.decompose(Z.position,Z.quaternion,Z.scale),Z.translateX(Ue),Z.translateZ(Be),Z.matrixWorld.compose(Z.position,Z.quaternion,Z.scale),Z.matrixWorldInverse.copy(Z.matrixWorld).invert(),Nt[10]===-1)Z.projectionMatrix.copy(rt.projectionMatrix),Z.projectionMatrixInverse.copy(rt.projectionMatrixInverse);else{let Pe=qt+Be,N=Yt+Be,hi=li-Ue,ne=ge+(_t-Ue),xe=fe*Yt/N*Pe,v=Qt*Yt/N*Pe;Z.projectionMatrix.makePerspective(hi,ne,xe,v,Pe,N),Z.projectionMatrixInverse.copy(Z.projectionMatrix).invert()}}function lt(Z,rt){if(rt===null)Z.matrixWorld.copy(Z.matrix);else Z.matrixWorld.multiplyMatrices(rt.matrixWorld,Z.matrix);Z.matrixWorldInverse.copy(Z.matrixWorld).invert()}this.updateCamera=function(Z){if(n===null)return;let{near:rt,far:xt}=Z;if(M.texture!==null){if(M.depthNear>0)rt=M.depthNear;if(M.depthFar>0)xt=M.depthFar}if(C.near=S.near=x.near=rt,C.far=S.far=x.far=xt,G!==C.near||J!==C.far)n.updateRenderState({depthNear:C.near,depthFar:C.far}),G=C.near,J=C.far;C.layers.mask=Z.layers.mask|6,x.layers.mask=C.layers.mask&-5,S.layers.mask=C.layers.mask&-3;let _t=Z.parent,Nt=C.cameras;lt(C,_t);for(let jt=0;jt<Nt.length;jt++)lt(Nt[jt],_t);if(Nt.length===2)et(C,x,S);else C.projectionMatrix.copy(x.projectionMatrix);wt(Z,C,_t)};function wt(Z,rt,xt){if(xt===null)Z.matrix.copy(rt.matrixWorld);else Z.matrix.copy(xt.matrixWorld),Z.matrix.invert(),Z.matrix.multiply(rt.matrixWorld);if(Z.matrix.decompose(Z.position,Z.quaternion,Z.scale),Z.updateMatrixWorld(!0),Z.projectionMatrix.copy(rt.projectionMatrix),Z.projectionMatrixInverse.copy(rt.projectionMatrixInverse),Z.isPerspectiveCamera)Z.fov=xr*2*Math.atan(1/Z.projectionMatrix.elements[5]),Z.zoom=1}this.getCamera=function(){return C},this.getFoveation=function(){if(d===null&&c===null)return;return o},this.setFoveation=function(Z){if(o=Z,d!==null)d.fixedFoveation=Z;if(c!==null&&c.fixedFoveation!==void 0)c.fixedFoveation=Z},this.hasDepthSensing=function(){return M.texture!==null},this.getDepthSensingMesh=function(){return M.getMesh(C)},this.getCameraTexture=function(Z){return m[Z]};let Mt=null;function ve(Z,rt){if(h=rt.getViewerPose(l||r),p=rt,h!==null){let xt=h.views;if(c!==null)t.setRenderTargetFramebuffer(A,c.framebuffer),t.setRenderTarget(A);let _t=!1;if(xt.length!==C.cameras.length)C.cameras.length=0,_t=!0;for(let Yt=0;Yt<xt.length;Yt++){let fe=xt[Yt],Qt=null;if(c!==null)Qt=c.getViewport(fe);else{let De=u.getViewSubImage(d,fe);if(Qt=De.viewport,Yt===0)t.setRenderTargetTextures(A,De.colorTexture,De.depthStencilTexture),t.setRenderTarget(A)}let Zt=V[Yt];if(Zt===void 0)Zt=new Ze,Zt.layers.enable(Yt),Zt.viewport=new ee,V[Yt]=Zt;if(Zt.matrix.fromArray(fe.transform.matrix),Zt.matrix.decompose(Zt.position,Zt.quaternion,Zt.scale),Zt.projectionMatrix.fromArray(fe.projectionMatrix),Zt.projectionMatrixInverse.copy(Zt.projectionMatrix).invert(),Zt.viewport.set(Qt.x,Qt.y,Qt.width,Qt.height),Yt===0)C.matrix.copy(Zt.matrix),C.matrix.decompose(C.position,C.quaternion,C.scale);if(_t===!0)C.cameras.push(Zt)}let Nt=n.enabledFeatures;if(Nt&&Nt.includes("depth-sensing")&&n.depthUsage=="gpu-optimized"&&y){u=i.getBinding();let Yt=u.getDepthInformation(xt[0]);if(Yt&&Yt.isValid&&Yt.texture)M.init(Yt,n.renderState)}if(Nt&&Nt.includes("camera-access")&&y){t.state.unbindTexture(),u=i.getBinding();for(let Yt=0;Yt<xt.length;Yt++){let fe=xt[Yt].camera;if(fe){let Qt=m[fe];if(!Qt)Qt=new Gr,m[fe]=Qt;let Zt=u.getCameraImage(fe);Qt.sourceTexture=Zt}}}}for(let xt=0;xt<b.length;xt++){let _t=E[xt],Nt=b[xt];if(_t!==null&&Nt!==void 0)Nt.update(_t,rt,l||r)}if(Mt)Mt(Z,rt);if(rt.detectedPlanes)i.dispatchEvent({type:"planesdetected",data:rt});p=null}let he=new Yu;he.setAnimationLoop(ve),this.setAnimationLoop=function(Z){Mt=Z},this.dispose=function(){}}}var n_=new Ut,ad=new Ot;ad.set(-1,0,0,0,1,0,0,0,1);function s_(t,e){function i(m,f){if(m.matrixAutoUpdate===!0)m.updateMatrix();f.value.copy(m.matrix)}function n(m,f){if(f.color.getRGB(m.fogColor.value,Qo(t)),f.isFog)m.fogNear.value=f.near,m.fogFar.value=f.far;else if(f.isFogExp2)m.fogDensity.value=f.density}function s(m,f,R,A,b){if(f.isNodeMaterial)f.uniformsNeedUpdate=!1;else if(f.isMeshBasicMaterial)r(m,f);else if(f.isMeshLambertMaterial){if(r(m,f),f.envMap)m.envMapIntensity.value=f.envMapIntensity}else if(f.isMeshToonMaterial)r(m,f),d(m,f);else if(f.isMeshPhongMaterial){if(r(m,f),u(m,f),f.envMap)m.envMapIntensity.value=f.envMapIntensity}else if(f.isMeshStandardMaterial){if(r(m,f),c(m,f),f.isMeshPhysicalMaterial)p(m,f,b)}else if(f.isMeshMatcapMaterial)r(m,f),y(m,f);else if(f.isMeshDepthMaterial)r(m,f);else if(f.isMeshDistanceMaterial)r(m,f),M(m,f);else if(f.isMeshNormalMaterial)r(m,f);else if(f.isLineBasicMaterial){if(a(m,f),f.isLineDashedMaterial)o(m,f)}else if(f.isPointsMaterial)l(m,f,R,A);else if(f.isSpriteMaterial)h(m,f);else if(f.isShadowMaterial)m.color.value.copy(f.color),m.opacity.value=f.opacity;else if(f.isShaderMaterial)f.uniformsNeedUpdate=!1}function r(m,f){if(m.opacity.value=f.opacity,f.color)m.diffuse.value.copy(f.color);if(f.emissive)m.emissive.value.copy(f.emissive).multiplyScalar(f.emissiveIntensity);if(f.map)m.map.value=f.map,i(f.map,m.mapTransform);if(f.alphaMap)m.alphaMap.value=f.alphaMap,i(f.alphaMap,m.alphaMapTransform);if(f.bumpMap){if(m.bumpMap.value=f.bumpMap,i(f.bumpMap,m.bumpMapTransform),m.bumpScale.value=f.bumpScale,f.side===qe)m.bumpScale.value*=-1}if(f.normalMap){if(m.normalMap.value=f.normalMap,i(f.normalMap,m.normalMapTransform),m.normalScale.value.copy(f.normalScale),f.side===qe)m.normalScale.value.negate()}if(f.displacementMap)m.displacementMap.value=f.displacementMap,i(f.displacementMap,m.displacementMapTransform),m.displacementScale.value=f.displacementScale,m.displacementBias.value=f.displacementBias;if(f.emissiveMap)m.emissiveMap.value=f.emissiveMap,i(f.emissiveMap,m.emissiveMapTransform);if(f.specularMap)m.specularMap.value=f.specularMap,i(f.specularMap,m.specularMapTransform);if(f.alphaTest>0)m.alphaTest.value=f.alphaTest;let R=e.get(f),{envMap:A,envMapRotation:b}=R;if(A){if(m.envMap.value=A,m.envMapRotation.value.setFromMatrix4(n_.makeRotationFromEuler(b)).transpose(),A.isCubeTexture&&A.isRenderTargetTexture===!1)m.envMapRotation.value.premultiply(ad);m.reflectivity.value=f.reflectivity,m.ior.value=f.ior,m.refractionRatio.value=f.refractionRatio}if(f.lightMap)m.lightMap.value=f.lightMap,m.lightMapIntensity.value=f.lightMapIntensity,i(f.lightMap,m.lightMapTransform);if(f.aoMap)m.aoMap.value=f.aoMap,m.aoMapIntensity.value=f.aoMapIntensity,i(f.aoMap,m.aoMapTransform)}function a(m,f){if(m.diffuse.value.copy(f.color),m.opacity.value=f.opacity,f.map)m.map.value=f.map,i(f.map,m.mapTransform)}function o(m,f){m.dashSize.value=f.dashSize,m.totalSize.value=f.dashSize+f.gapSize,m.scale.value=f.scale}function l(m,f,R,A){if(m.diffuse.value.copy(f.color),m.opacity.value=f.opacity,m.size.value=f.size*R,m.scale.value=A*0.5,f.map)m.map.value=f.map,i(f.map,m.uvTransform);if(f.alphaMap)m.alphaMap.value=f.alphaMap,i(f.alphaMap,m.alphaMapTransform);if(f.alphaTest>0)m.alphaTest.value=f.alphaTest}function h(m,f){if(m.diffuse.value.copy(f.color),m.opacity.value=f.opacity,m.rotation.value=f.rotation,f.map)m.map.value=f.map,i(f.map,m.mapTransform);if(f.alphaMap)m.alphaMap.value=f.alphaMap,i(f.alphaMap,m.alphaMapTransform);if(f.alphaTest>0)m.alphaTest.value=f.alphaTest}function u(m,f){m.specular.value.copy(f.specular),m.shininess.value=Math.max(f.shininess,0.0001)}function d(m,f){if(f.gradientMap)m.gradientMap.value=f.gradientMap}function c(m,f){if(m.metalness.value=f.metalness,f.metalnessMap)m.metalnessMap.value=f.metalnessMap,i(f.metalnessMap,m.metalnessMapTransform);if(m.roughness.value=f.roughness,f.roughnessMap)m.roughnessMap.value=f.roughnessMap,i(f.roughnessMap,m.roughnessMapTransform);if(f.envMap)m.envMapIntensity.value=f.envMapIntensity}function p(m,f,R){if(m.ior.value=f.ior,f.sheen>0){if(m.sheenColor.value.copy(f.sheenColor).multiplyScalar(f.sheen),m.sheenRoughness.value=f.sheenRoughness,f.sheenColorMap)m.sheenColorMap.value=f.sheenColorMap,i(f.sheenColorMap,m.sheenColorMapTransform);if(f.sheenRoughnessMap)m.sheenRoughnessMap.value=f.sheenRoughnessMap,i(f.sheenRoughnessMap,m.sheenRoughnessMapTransform)}if(f.clearcoat>0){if(m.clearcoat.value=f.clearcoat,m.clearcoatRoughness.value=f.clearcoatRoughness,f.clearcoatMap)m.clearcoatMap.value=f.clearcoatMap,i(f.clearcoatMap,m.clearcoatMapTransform);if(f.clearcoatRoughnessMap)m.clearcoatRoughnessMap.value=f.clearcoatRoughnessMap,i(f.clearcoatRoughnessMap,m.clearcoatRoughnessMapTransform);if(f.clearcoatNormalMap){if(m.clearcoatNormalMap.value=f.clearcoatNormalMap,i(f.clearcoatNormalMap,m.clearcoatNormalMapTransform),m.clearcoatNormalScale.value.copy(f.clearcoatNormalScale),f.side===qe)m.clearcoatNormalScale.value.negate()}}if(f.dispersion>0)m.dispersion.value=f.dispersion;if(f.iridescence>0){if(m.iridescence.value=f.iridescence,m.iridescenceIOR.value=f.iridescenceIOR,m.iridescenceThicknessMinimum.value=f.iridescenceThicknessRange[0],m.iridescenceThicknessMaximum.value=f.iridescenceThicknessRange[1],f.iridescenceMap)m.iridescenceMap.value=f.iridescenceMap,i(f.iridescenceMap,m.iridescenceMapTransform);if(f.iridescenceThicknessMap)m.iridescenceThicknessMap.value=f.iridescenceThicknessMap,i(f.iridescenceThicknessMap,m.iridescenceThicknessMapTransform)}if(f.transmission>0){if(m.transmission.value=f.transmission,m.transmissionSamplerMap.value=R.texture,m.transmissionSamplerSize.value.set(R.width,R.height),f.transmissionMap)m.transmissionMap.value=f.transmissionMap,i(f.transmissionMap,m.transmissionMapTransform);if(m.thickness.value=f.thickness,f.thicknessMap)m.thicknessMap.value=f.thicknessMap,i(f.thicknessMap,m.thicknessMapTransform);m.attenuationDistance.value=f.attenuationDistance,m.attenuationColor.value.copy(f.attenuationColor)}if(f.anisotropy>0){if(m.anisotropyVector.value.set(f.anisotropy*Math.cos(f.anisotropyRotation),f.anisotropy*Math.sin(f.anisotropyRotation)),f.anisotropyMap)m.anisotropyMap.value=f.anisotropyMap,i(f.anisotropyMap,m.anisotropyMapTransform)}if(m.specularIntensity.value=f.specularIntensity,m.specularColor.value.copy(f.specularColor),f.specularColorMap)m.specularColorMap.value=f.specularColorMap,i(f.specularColorMap,m.specularColorMapTransform);if(f.specularIntensityMap)m.specularIntensityMap.value=f.specularIntensityMap,i(f.specularIntensityMap,m.specularIntensityMapTransform)}function y(m,f){if(f.matcap)m.matcap.value=f.matcap}function M(m,f){let R=e.get(f).light;m.referencePosition.value.setFromMatrixPosition(R.matrixWorld),m.nearDistance.value=R.shadow.camera.near,m.farDistance.value=R.shadow.camera.far}return{refreshFogUniforms:n,refreshMaterialUniforms:s}}function r_(t,e,i,n){let s={},r={},a=[],o=t.getParameter(t.MAX_UNIFORM_BUFFER_BINDINGS);function l(b,E){let T=E.program;n.uniformBlockBinding(b,T)}function h(b,E){let T=s[b.id];if(T===void 0)m(b),T=u(b),s[b.id]=T,b.addEventListener("dispose",R);let P=E.program;n.updateUBOMapping(b,P);let x=e.render.frame;if(r[b.id]!==x)c(b),r[b.id]=x}function u(b){let E=d();b.__bindingPointIndex=E;let T=t.createBuffer(),{__size:P,usage:x}=b;return t.bindBuffer(t.UNIFORM_BUFFER,T),t.bufferData(t.UNIFORM_BUFFER,P,x),t.bindBuffer(t.UNIFORM_BUFFER,null),t.bindBufferBase(t.UNIFORM_BUFFER,E,T),T}function d(){for(let b=0;b<o;b++)if(a.indexOf(b)===-1)return a.push(b),b;return Dt("WebGLRenderer: Maximum number of simultaneously usable uniforms groups reached."),0}function c(b){let E=s[b.id],{uniforms:T,__cache:P}=b;t.bindBuffer(t.UNIFORM_BUFFER,E);for(let x=0,S=T.length;x<S;x++){let V=T[x];if(Array.isArray(V))for(let C=0,G=V.length;C<G;C++)p(V[C],x,C,P);else p(V,x,0,P)}t.bindBuffer(t.UNIFORM_BUFFER,null)}function p(b,E,T,P){if(M(b,E,T,P)===!0){let{__offset:x,value:S}=b;if(Array.isArray(S)){let V=0;for(let C=0;C<S.length;C++){let G=S[C],J=f(G);if(y(G,b.__data,V),typeof G!=="number"&&typeof G!=="boolean"&&!G.isMatrix3&&!ArrayBuffer.isView(G))V+=J.storage/Float32Array.BYTES_PER_ELEMENT}}else y(S,b.__data,0);t.bufferSubData(t.UNIFORM_BUFFER,x,b.__data)}}function y(b,E,T){if(typeof b==="number"||typeof b==="boolean")E[0]=b;else if(b.isMatrix3)E[0]=b.elements[0],E[1]=b.elements[1],E[2]=b.elements[2],E[3]=0,E[4]=b.elements[3],E[5]=b.elements[4],E[6]=b.elements[5],E[7]=0,E[8]=b.elements[6],E[9]=b.elements[7],E[10]=b.elements[8],E[11]=0;else if(ArrayBuffer.isView(b))E.set(new b.constructor(b.buffer,b.byteOffset,E.length));else b.toArray(E,T)}function M(b,E,T,P){let x=b.value,S=E+"_"+T;if(P[S]===void 0){if(typeof x==="number"||typeof x==="boolean")P[S]=x;else if(ArrayBuffer.isView(x))P[S]=x.slice();else P[S]=x.clone();return!0}else{let V=P[S];if(typeof x==="number"||typeof x==="boolean"){if(V!==x)return P[S]=x,!0}else if(ArrayBuffer.isView(x))return!0;else if(V.equals(x)===!1)return V.copy(x),!0}return!1}function m(b){let E=b.uniforms,T=0,P=16;for(let S=0,V=E.length;S<V;S++){let C=Array.isArray(E[S])?E[S]:[E[S]];for(let G=0,J=C.length;G<J;G++){let k=C[G],q=Array.isArray(k.value)?k.value:[k.value];for(let W=0,O=q.length;W<O;W++){let Q=q[W],et=f(Q),lt=T%P,wt=lt%et.boundary,Mt=lt+wt;if(T+=wt,Mt!==0&&P-Mt<et.storage)T+=P-Mt;k.__data=new Float32Array(et.storage/Float32Array.BYTES_PER_ELEMENT),k.__offset=T,T+=et.storage}}}let x=T%P;if(x>0)T+=P-x;return b.__size=T,b.__cache={},this}function f(b){let E={boundary:0,storage:0};if(typeof b==="number"||typeof b==="boolean")E.boundary=4,E.storage=4;else if(b.isVector2)E.boundary=8,E.storage=8;else if(b.isVector3||b.isColor)E.boundary=16,E.storage=12;else if(b.isVector4)E.boundary=16,E.storage=16;else if(b.isMatrix3)E.boundary=48,E.storage=48;else if(b.isMatrix4)E.boundary=64,E.storage=64;else if(b.isTexture)Pt("WebGLRenderer: Texture samplers can not be part of an uniforms group.");else if(ArrayBuffer.isView(b))E.boundary=16,E.storage=b.byteLength;else Pt("WebGLRenderer: Unsupported uniform value type.",b);return E}function R(b){let E=b.target;E.removeEventListener("dispose",R);let T=a.indexOf(E.__bindingPointIndex);a.splice(T,1),t.deleteBuffer(s[E.id]),delete s[E.id],delete r[E.id]}function A(){for(let b in s)t.deleteBuffer(s[b]);a=[],s={},r={}}return{bind:l,update:h,dispose:A}}var a_=new Uint16Array([12469,15057,12620,14925,13266,14620,13807,14376,14323,13990,14545,13625,14713,13328,14840,12882,14931,12528,14996,12233,15039,11829,15066,11525,15080,11295,15085,10976,15082,10705,15073,10495,13880,14564,13898,14542,13977,14430,14158,14124,14393,13732,14556,13410,14702,12996,14814,12596,14891,12291,14937,11834,14957,11489,14958,11194,14943,10803,14921,10506,14893,10278,14858,9960,14484,14039,14487,14025,14499,13941,14524,13740,14574,13468,14654,13106,14743,12678,14818,12344,14867,11893,14889,11509,14893,11180,14881,10751,14852,10428,14812,10128,14765,9754,14712,9466,14764,13480,14764,13475,14766,13440,14766,13347,14769,13070,14786,12713,14816,12387,14844,11957,14860,11549,14868,11215,14855,10751,14825,10403,14782,10044,14729,9651,14666,9352,14599,9029,14967,12835,14966,12831,14963,12804,14954,12723,14936,12564,14917,12347,14900,11958,14886,11569,14878,11247,14859,10765,14828,10401,14784,10011,14727,9600,14660,9289,14586,8893,14508,8533,15111,12234,15110,12234,15104,12216,15092,12156,15067,12010,15028,11776,14981,11500,14942,11205,14902,10752,14861,10393,14812,9991,14752,9570,14682,9252,14603,8808,14519,8445,14431,8145,15209,11449,15208,11451,15202,11451,15190,11438,15163,11384,15117,11274,15055,10979,14994,10648,14932,10343,14871,9936,14803,9532,14729,9218,14645,8742,14556,8381,14461,8020,14365,7603,15273,10603,15272,10607,15267,10619,15256,10631,15231,10614,15182,10535,15118,10389,15042,10167,14963,9787,14883,9447,14800,9115,14710,8665,14615,8318,14514,7911,14411,7507,14279,7198,15314,9675,15313,9683,15309,9712,15298,9759,15277,9797,15229,9773,15166,9668,15084,9487,14995,9274,14898,8910,14800,8539,14697,8234,14590,7790,14479,7409,14367,7067,14178,6621,15337,8619,15337,8631,15333,8677,15325,8769,15305,8871,15264,8940,15202,8909,15119,8775,15022,8565,14916,8328,14804,8009,14688,7614,14569,7287,14448,6888,14321,6483,14088,6171,15350,7402,15350,7419,15347,7480,15340,7613,15322,7804,15287,7973,15229,8057,15148,8012,15046,7846,14933,7611,14810,7357,14682,7069,14552,6656,14421,6316,14251,5948,14007,5528,15356,5942,15356,5977,15353,6119,15348,6294,15332,6551,15302,6824,15249,7044,15171,7122,15070,7050,14949,6861,14818,6611,14679,6349,14538,6067,14398,5651,14189,5311,13935,4958,15359,4123,15359,4153,15356,4296,15353,4646,15338,5160,15311,5508,15263,5829,15188,6042,15088,6094,14966,6001,14826,5796,14678,5543,14527,5287,14377,4985,14133,4586,13869,4257,15360,1563,15360,1642,15358,2076,15354,2636,15341,3350,15317,4019,15273,4429,15203,4732,15105,4911,14981,4932,14836,4818,14679,4621,14517,4386,14359,4156,14083,3795,13808,3437,15360,122,15360,137,15358,285,15355,636,15344,1274,15322,2177,15281,2765,15215,3223,15120,3451,14995,3569,14846,3567,14681,3466,14511,3305,14344,3121,14037,2800,13753,2467,15360,0,15360,1,15359,21,15355,89,15346,253,15325,479,15287,796,15225,1148,15133,1492,15008,1749,14856,1882,14685,1886,14506,1783,14324,1608,13996,1398,13702,1183]),Pi=null;function o_(){if(Pi===null)Pi=new Br(a_,16,16,wn,Hi),Pi.name="DFG_LUT",Pi.minFilter=je,Pi.magFilter=je,Pi.wrapS=vr,Pi.wrapT=vr,Pi.generateMipmaps=!1,Pi.needsUpdate=!0;return Pi}class Cl{constructor(t={}){let{canvas:e=xu(),context:i=null,depth:n=!0,stencil:s=!1,alpha:r=!1,antialias:a=!1,premultipliedAlpha:o=!0,preserveDrawingBuffer:l=!1,powerPreference:h="default",failIfMajorPerformanceCaveat:u=!1,reversedDepthBuffer:d=!1,outputBufferType:c=Mi}=t;this.isWebGLRenderer=!0;let p;if(i!==null){if(typeof WebGLRenderingContext<"u"&&i instanceof WebGLRenderingContext)throw Error("THREE.WebGLRenderer: WebGL 1 is not supported since r163.");p=i.getContextAttributes().alpha}else p=r;let y=c,M=new Set([co,ho,lo]),m=new Set([Mi,sn,As,ts,ao,oo]),f=new Uint32Array(4),R=new Int32Array(4),A=new w,b=null,E=null,T=[],P=[],x=null;this.domElement=e,this.debug={checkShaderErrors:!0,onShaderError:null},this.autoClear=!0,this.autoClearColor=!0,this.autoClearDepth=!0,this.autoClearStencil=!0,this.sortObjects=!0,this.clippingPlanes=[],this.localClippingEnabled=!1,this.toneMapping=Si,this.toneMappingExposure=1,this.transmissionResolutionScale=1;let S=this,V=!1,C=null,G=null,J=null,k=null;this._outputColorSpace=cu;let q=0,W=0,O=null,Q=-1,et=null,lt=new ee,wt=new ee,Mt=null,ve=new Gt(0),he=0,{width:Z,height:rt}=e,xt=1,_t=null,Nt=null,jt=new ee(0,0,Z,rt),qt=new ee(0,0,Z,rt),Yt=!1,fe=new zr,Qt=!1,Zt=!1,De=new Ut,li=new w,ge=new ee,Be={background:null,fog:null,environment:null,overrideMaterial:null,isScene:!0},Ue=!1;function Pe(){return O===null?xt:1}let N=i;function hi(_,D){return e.getContext(_,D)}try{let _={alpha:!0,depth:n,stencil:s,antialias:a,premultipliedAlpha:o,preserveDrawingBuffer:l,powerPreference:h,failIfMajorPerformanceCaveat:u};if("setAttribute"in e)e.setAttribute("data-engine",`three.js r${yc}`);if(e.addEventListener("webglcontextlost",Bt,!1),e.addEventListener("webglcontextrestored",be,!1),e.addEventListener("webglcontextcreationerror",pe,!1),N===null){if(N=hi("webgl2",_),N===null)if(hi("webgl2"))throw Error("THREE.WebGLRenderer: Error creating WebGL context with your selected attributes.");else throw Error("THREE.WebGLRenderer: Error creating WebGL context.")}}catch(_){throw Dt("WebGLRenderer: "+_.message),_}let ne,xe,v,g,I,z,j,it,ht,H,Y,mt,Tt,ct,nt,It,Lt,ie,L,st,X,at,gt;function K(){if(ne=new pg(N),ne.init(),X=new t_(N,ne),xe=new ag(N,ne,t,X),v=new jx(N,ne),xe.reversedDepthBuffer&&d)v.buffers.depth.setReversed(!0);G=N.createFramebuffer(),J=N.createFramebuffer(),k=N.createFramebuffer(),g=new xg(N),I=new Bx,z=new Qx(N,ne,v,I,xe,X,g),j=new fg(S),it=new bp(N),at=new sg(N,it),ht=new mg(N,it,g,at),H=new yg(N,ht,it,at,g),ie=new _g(N,xe,z),nt=new og(I),Y=new Ox(S,j,ne,xe,at,nt),mt=new s_(S,I),Tt=new kx,ct=new qx(ne),Lt=new ng(S,j,v,H,p,o),It=new Kx(S,H,xe),gt=new r_(N,g,xe,v),L=new rg(N,ne,g),st=new gg(N,ne,g),g.programs=Y.programs,S.capabilities=xe,S.extensions=ne,S.properties=I,S.renderLists=Tt,S.shadowMap=It,S.state=v,S.info=g}if(K(),y!==Mi)x=new bg(y,e.width,e.height,a,n,s);let ot=new rd(S,N);this.xr=ot,this.getContext=function(){return N},this.getContextAttributes=function(){return N.getContextAttributes()},this.forceContextLoss=function(){let _=ne.get("WEBGL_lose_context");if(_)_.loseContext()},this.forceContextRestore=function(){let _=ne.get("WEBGL_lose_context");if(_)_.restoreContext()},this.getPixelRatio=function(){return xt},this.setPixelRatio=function(_){if(_===void 0)return;xt=_,this.setSize(Z,rt,!1)},this.getSize=function(_){return _.set(Z,rt)},this.setSize=function(_,D,B=!0){if(ot.isPresenting){Pt("WebGLRenderer: Can't change size while VR device is presenting.");return}if(Z=_,rt=D,e.width=Math.floor(_*xt),e.height=Math.floor(D*xt),B===!0)e.style.width=_+"px",e.style.height=D+"px";if(x!==null)x.setSize(e.width,e.height);this.setViewport(0,0,_,D)},this.getDrawingBufferSize=function(_){return _.set(Z*xt,rt*xt).floor()},this.setDrawingBufferSize=function(_,D,B){Z=_,rt=D,xt=B,e.width=Math.floor(_*B),e.height=Math.floor(D*B),this.setViewport(0,0,_,D)},this.setEffects=function(_){if(y===Mi){Dt("WebGLRenderer: setEffects() requires outputBufferType set to HalfFloatType or FloatType.");return}if(_){for(let D=0;D<_.length;D++)if(_[D].isOutputPass===!0){Pt("WebGLRenderer: OutputPass is not needed in setEffects(). Tone mapping and color space conversion are applied automatically.");break}}x.setEffects(_||[])},this.getCurrentViewport=function(_){return _.copy(lt)},this.getViewport=function(_){return _.copy(jt)},this.setViewport=function(_,D,B,U){if(_.isVector4)jt.set(_.x,_.y,_.z,_.w);else jt.set(_,D,B,U);v.viewport(lt.copy(jt).multiplyScalar(xt).round())},this.getScissor=function(_){return _.copy(qt)},this.setScissor=function(_,D,B,U){if(_.isVector4)qt.set(_.x,_.y,_.z,_.w);else qt.set(_,D,B,U);v.scissor(wt.copy(qt).multiplyScalar(xt).round())},this.getScissorTest=function(){return Yt},this.setScissorTest=function(_){v.setScissorTest(Yt=_)},this.setOpaqueSort=function(_){_t=_},this.setTransparentSort=function(_){Nt=_},this.getClearColor=function(_){return _.copy(Lt.getClearColor())},this.setClearColor=function(){Lt.setClearColor(...arguments)},this.getClearAlpha=function(){return Lt.getClearAlpha()},this.setClearAlpha=function(){Lt.setClearAlpha(...arguments)},this.clear=function(_=!0,D=!0,B=!0){let U=0;if(_){let F=!1;if(O!==null){let ft=O.texture.format;F=M.has(ft)}if(F){let ft=O.texture.type,bt=m.has(ft),dt=Lt.getClearColor(),Et=Lt.getClearAlpha(),{r:At,g:kt,b:Wt}=dt;if(bt)f[0]=At,f[1]=kt,f[2]=Wt,f[3]=Et,N.clearBufferuiv(N.COLOR,0,f);else R[0]=At,R[1]=kt,R[2]=Wt,R[3]=Et,N.clearBufferiv(N.COLOR,0,R)}else U|=N.COLOR_BUFFER_BIT}if(D)U|=N.DEPTH_BUFFER_BIT,this.state.buffers.depth.setMask(!0);if(B)U|=N.STENCIL_BUFFER_BIT,this.state.buffers.stencil.setMask(4294967295);if(U!==0)N.clear(U)},this.clearColor=function(){this.clear(!0,!1,!1)},this.clearDepth=function(){this.clear(!1,!0,!1)},this.clearStencil=function(){this.clear(!1,!1,!0)},this.setNodesHandler=function(_){_.setRenderer(this),C=_},this.dispose=function(){e.removeEventListener("webglcontextlost",Bt,!1),e.removeEventListener("webglcontextrestored",be,!1),e.removeEventListener("webglcontextcreationerror",pe,!1),Lt.dispose(),Tt.dispose(),ct.dispose(),I.dispose(),j.dispose(),H.dispose(),at.dispose(),gt.dispose(),Y.dispose(),ot.dispose(),ot.removeEventListener("sessionstart",zh),ot.removeEventListener("sessionend",kh),pn.stop()};function Bt(_){_.preventDefault(),Yo("WebGLRenderer: Context Lost."),V=!0}function be(){Yo("WebGLRenderer: Context Restored."),V=!1;let _=g.autoReset,D=It.enabled,B=It.autoUpdate,U=It.needsUpdate,F=It.type;K(),g.autoReset=_,It.enabled=D,It.autoUpdate=B,It.needsUpdate=U,It.type=F}function pe(_){Dt("WebGLRenderer: A WebGL context could not be created. Reason: ",_.statusMessage)}function wi(_){let D=_.target;D.removeEventListener("dispose",wi),Ni(D)}function Ni(_){Df(_),I.remove(_)}function Df(_){let D=I.get(_).programs;if(D!==void 0){if(D.forEach(function(B){Y.releaseProgram(B)}),_.isShaderMaterial)Y.releaseShaderCache(_)}}this.renderBufferDirect=function(_,D,B,U,F,ft){if(D===null)D=Be;let bt=F.isMesh&&F.matrixWorld.determinantAffine()<0,dt=Of(_,D,B,U,F);v.setMaterial(U,bt);let Et=B.index,At=1;if(U.wireframe===!0){if(Et=ht.getWireframeAttribute(B),Et===void 0)return;At=2}let kt=B.drawRange,Wt=B.attributes.position,Rt=kt.start*At,le=(kt.start+kt.count)*At;if(ft!==null)Rt=Math.max(Rt,ft.start*At),le=Math.min(le,(ft.start+ft.count)*At);if(Et!==null)Rt=Math.max(Rt,0),le=Math.min(le,Et.count);else if(Wt!==void 0&&Wt!==null)Rt=Math.max(Rt,0),le=Math.min(le,Wt.count);let we=le-Rt;if(we<0||we===1/0)return;at.setup(F,U,dt,B,Et);let Se,ce=L;if(Et!==null)Se=it.get(Et),ce=st,ce.setIndex(Se);if(F.isMesh)if(U.wireframe===!0)v.setLineWidth(U.wireframeLinewidth*Pe()),ce.setMode(N.LINES);else ce.setMode(N.TRIANGLES);else if(F.isLine){let Ge=U.linewidth;if(Ge===void 0)Ge=1;if(v.setLineWidth(Ge*Pe()),F.isLineSegments)ce.setMode(N.LINES);else if(F.isLineLoop)ce.setMode(N.LINE_LOOP);else ce.setMode(N.LINE_STRIP)}else if(F.isPoints)ce.setMode(N.POINTS);else if(F.isSprite)ce.setMode(N.TRIANGLES);if(F.isBatchedMesh)if(!ne.get("WEBGL_multi_draw")){let{_multiDrawStarts:Ge,_multiDrawCounts:yt,_multiDrawCount:ri}=F,te=Et?it.get(Et).bytesPerElement:1,ci=I.get(U).currentProgram.getUniforms();for(let Ei=0;Ei<ri;Ei++)ci.setValue(N,"_gl_DrawID",Ei),ce.render(Ge[Ei]/te,yt[Ei])}else ce.renderMultiDraw(F._multiDrawStarts,F._multiDrawCounts,F._multiDrawCount);else if(F.isInstancedMesh)ce.renderInstances(Rt,we,F.count);else if(B.isInstancedBufferGeometry){let Ge=B._maxInstanceCount!==void 0?B._maxInstanceCount:1/0,yt=Math.min(B.instanceCount,Ge);ce.renderInstances(Rt,we,yt)}else ce.render(Rt,we)};function Bh(_,D,B){if(_.transparent===!0&&_.side===Ai&&_.forceSinglePass===!1)_.side=qe,_.needsUpdate=!0,$s(_,D,B),_.side=Kn,_.needsUpdate=!0,$s(_,D,B),_.side=Ai;else $s(_,D,B)}this.compile=function(_,D,B=null){if(B===null)B=_;if(E=ct.get(B),E.init(D),P.push(E),B.traverseVisible(function(F){if(F.isLight&&F.layers.test(D.layers)){if(E.pushLight(F),F.castShadow)E.pushShadow(F)}}),_!==B)_.traverseVisible(function(F){if(F.isLight&&F.layers.test(D.layers)){if(E.pushLight(F),F.castShadow)E.pushShadow(F)}});E.setupLights();let U=new Set;return _.traverse(function(F){if(!(F.isMesh||F.isPoints||F.isLine||F.isSprite))return;let ft=F.material;if(ft)if(Array.isArray(ft))for(let bt=0;bt<ft.length;bt++){let dt=ft[bt];Bh(dt,B,F),U.add(dt)}else Bh(ft,B,F),U.add(ft)}),E=P.pop(),U},this.compileAsync=function(_,D,B=null){let U=this.compile(_,D,B);return new Promise((F)=>{function ft(){if(U.forEach(function(bt){if(I.get(bt).currentProgram.isReady())U.delete(bt)}),U.size===0){F(_);return}setTimeout(ft,10)}if(ne.get("KHR_parallel_shader_compile")!==null)ft();else setTimeout(ft,10)})};let xa=null;function Uf(_){if(xa)xa(_)}function zh(){pn.stop()}function kh(){pn.start()}let pn=new Yu;if(pn.setAnimationLoop(Uf),typeof self<"u")pn.setContext(self);this.setAnimationLoop=function(_){xa=_,ot.setAnimationLoop(_),_===null?pn.stop():pn.start()},ot.addEventListener("sessionstart",zh),ot.addEventListener("sessionend",kh),this.render=function(_,D){if(D!==void 0&&D.isCamera!==!0){Dt("WebGLRenderer.render: camera is not an instance of THREE.Camera.");return}if(V===!0)return;if(C!==null)C.renderStart(_,D);let B=ot.enabled===!0&&ot.isPresenting===!0,U=x!==null&&(O===null||B)&&x.begin(S,O);if(_.matrixWorldAutoUpdate===!0)_.updateMatrixWorld();if(D.parent===null&&D.matrixWorldAutoUpdate===!0)D.updateMatrixWorld();if(ot.enabled===!0&&ot.isPresenting===!0&&(x===null||x.isCompositing()===!1)){if(ot.cameraAutoUpdate===!0)ot.updateCamera(D);D=ot.getCamera()}if(_.isScene===!0)_.onBeforeRender(S,_,D,O);if(E=ct.get(_,P.length),E.init(D),E.state.textureUnits=z.getTextureUnits(),P.push(E),De.multiplyMatrices(D.projectionMatrix,D.matrixWorldInverse),fe.setFromProjectionMatrix(De,qo,D.reversedDepth),Zt=this.localClippingEnabled,Qt=nt.init(this.clippingPlanes,Zt),b=Tt.get(_,T.length),b.init(),T.push(b),ot.enabled===!0&&ot.isPresenting===!0){let bt=S.xr.getDepthSensingMesh();if(bt!==null)_a(bt,D,-1/0,S.sortObjects)}if(_a(_,D,0,S.sortObjects),b.finish(),S.sortObjects===!0)b.sort(_t,Nt,D.reversedDepth);if(Ue=ot.enabled===!1||ot.isPresenting===!1||ot.hasDepthSensing()===!1,Ue)Lt.addToRenderList(b,_);if(this.info.render.frame++,this.info.autoReset===!0)this.info.reset();if(Qt===!0)nt.beginShadows();let F=E.state.shadowsArray;if(It.render(F,_,D),Qt===!0)nt.endShadows();if((U&&x.hasRenderPass())===!1){let bt=b.opaque,dt=b.transmissive;if(E.setupLights(),D.isArrayCamera){let Et=D.cameras;if(dt.length>0)for(let At=0,kt=Et.length;At<kt;At++){let Wt=Et[At];Hh(bt,dt,_,Wt)}if(Ue)Lt.render(_);for(let At=0,kt=Et.length;At<kt;At++){let Wt=Et[At];Gh(b,_,Wt,Wt.viewport)}}else{if(dt.length>0)Hh(bt,dt,_,D);if(Ue)Lt.render(_);Gh(b,_,D)}}if(O!==null&&W===0)z.updateMultisampleRenderTarget(O),z.updateRenderTargetMipmap(O);if(U)x.end(S);if(_.isScene===!0)_.onAfterRender(S,_,D);if(at.resetDefaultState(),Q=-1,et=null,P.pop(),P.length>0){if(E=P[P.length-1],z.setTextureUnits(E.state.textureUnits),Qt===!0)nt.setGlobalState(S.clippingPlanes,E.state.camera)}else E=null;if(T.pop(),T.length>0)b=T[T.length-1];else b=null;if(C!==null)C.renderEnd()};function _a(_,D,B,U){if(_.visible===!1)return;if(_.layers.test(D.layers)){if(_.isGroup)B=_.renderOrder;else if(_.isLOD){if(_.autoUpdate===!0)_.update(D)}else if(_.isLightProbeGrid)E.pushLightProbeGrid(_);else if(_.isLight){if(E.pushLight(_),_.castShadow)E.pushShadow(_)}else if(_.isSprite){if(!_.frustumCulled||fe.intersectsSprite(_)){if(U)ge.setFromMatrixPosition(_.matrixWorld).applyMatrix4(De);let bt=H.update(_),dt=_.material;if(dt.visible)b.push(_,bt,dt,B,ge.z,null)}}else if(_.isMesh||_.isLine||_.isPoints){if(!_.frustumCulled||fe.intersectsObject(_)){let bt=H.update(_),dt=_.material;if(U){if(_.boundingSphere!==void 0){if(_.boundingSphere===null)_.computeBoundingSphere();ge.copy(_.boundingSphere.center)}else{if(bt.boundingSphere===null)bt.computeBoundingSphere();ge.copy(bt.boundingSphere.center)}ge.applyMatrix4(_.matrixWorld).applyMatrix4(De)}if(Array.isArray(dt)){let Et=bt.groups;for(let At=0,kt=Et.length;At<kt;At++){let Wt=Et[At],Rt=dt[Wt.materialIndex];if(Rt&&Rt.visible)b.push(_,bt,Rt,B,ge.z,Wt)}}else if(dt.visible)b.push(_,bt,dt,B,ge.z,null)}}}let ft=_.children;for(let bt=0,dt=ft.length;bt<dt;bt++)_a(ft[bt],D,B,U)}function Gh(_,D,B,U){let{opaque:F,transmissive:ft,transparent:bt}=_;if(E.setupLightsView(B),Qt===!0)nt.setGlobalState(S.clippingPlanes,B);if(U)v.viewport(lt.copy(U));if(F.length>0)Zs(F,D,B);if(ft.length>0)Zs(ft,D,B);if(bt.length>0)Zs(bt,D,B);v.buffers.depth.setTest(!0),v.buffers.depth.setMask(!0),v.buffers.color.setMask(!0),v.setPolygonOffset(!1)}function Hh(_,D,B,U){if((B.isScene===!0?B.overrideMaterial:null)!==null)return;if(E.state.transmissionRenderTarget[U.id]===void 0){let Rt=ne.has("EXT_color_buffer_half_float")||ne.has("EXT_color_buffer_float");E.state.transmissionRenderTarget[U.id]=new pi(1,1,{generateMipmaps:!0,type:Rt?Hi:Mi,minFilter:bn,samples:Math.max(4,xe.samples),stencilBuffer:s,resolveDepthBuffer:!1,resolveStencilBuffer:!1,colorSpace:$t.workingColorSpace})}let ft=E.state.transmissionRenderTarget[U.id],bt=U.viewport||lt;ft.setSize(bt.z*S.transmissionResolutionScale,bt.w*S.transmissionResolutionScale);let dt=S.getRenderTarget(),Et=S.getActiveCubeFace(),At=S.getActiveMipmapLevel();if(S.setRenderTarget(ft),S.getClearColor(ve),he=S.getClearAlpha(),he<1)S.setClearColor(16777215,0.5);if(S.clear(),Ue)Lt.render(B);let kt=S.toneMapping;S.toneMapping=Si;let Wt=U.viewport;if(U.viewport!==void 0)U.viewport=void 0;if(E.setupLightsView(U),Qt===!0)nt.setGlobalState(S.clippingPlanes,U);if(Zs(_,B,U),z.updateMultisampleRenderTarget(ft),z.updateRenderTargetMipmap(ft),ne.has("WEBGL_multisampled_render_to_texture")===!1){let Rt=!1;for(let le=0,we=D.length;le<we;le++){let Se=D[le],{object:ce,geometry:Ge,material:yt,group:ri}=Se;if(yt.side===Ai&&ce.layers.test(U.layers)){let te=yt.side;yt.side=qe,yt.needsUpdate=!0,Vh(ce,B,U,Ge,yt,ri),yt.side=te,yt.needsUpdate=!0,Rt=!0}}if(Rt===!0)z.updateMultisampleRenderTarget(ft),z.updateRenderTargetMipmap(ft)}if(S.setRenderTarget(dt,Et,At),S.setClearColor(ve,he),Wt!==void 0)U.viewport=Wt;S.toneMapping=kt}function Zs(_,D,B){let U=D.isScene===!0?D.overrideMaterial:null;for(let F=0,ft=_.length;F<ft;F++){let bt=_[F],{object:dt,geometry:Et,group:At}=bt,kt=bt.material;if(kt.allowOverride===!0&&U!==null)kt=U;if(dt.layers.test(B.layers))Vh(dt,D,B,Et,kt,At)}}function Vh(_,D,B,U,F,ft){if(_.onBeforeRender(S,D,B,U,F,ft),_.modelViewMatrix.multiplyMatrices(B.matrixWorldInverse,_.matrixWorld),_.normalMatrix.getNormalMatrix(_.modelViewMatrix),F.onBeforeRender(S,D,B,U,_,ft),F.transparent===!0&&F.side===Ai&&F.forceSinglePass===!1)F.side=qe,F.needsUpdate=!0,S.renderBufferDirect(B,D,U,F,_,ft),F.side=Kn,F.needsUpdate=!0,S.renderBufferDirect(B,D,U,F,_,ft),F.side=Ai;else S.renderBufferDirect(B,D,U,F,_,ft);_.onAfterRender(S,D,B,U,F,ft)}function $s(_,D,B){if(D.isScene!==!0)D=Be;let U=I.get(_),F=E.state.lights,ft=E.state.shadowsArray,bt=F.state.version,dt=Y.getParameters(_,F.state,ft,D,B,E.state.lightProbeGridArray),Et=Y.getProgramCacheKey(dt),At=U.programs;U.environment=_.isMeshStandardMaterial||_.isMeshLambertMaterial||_.isMeshPhongMaterial?D.environment:null,U.fog=D.fog;let kt=_.isMeshStandardMaterial||_.isMeshLambertMaterial&&!_.envMap||_.isMeshPhongMaterial&&!_.envMap;if(U.envMap=j.get(_.envMap||U.environment,kt),U.envMapRotation=U.environment!==null&&_.envMap===null?D.environmentRotation:_.envMapRotation,At===void 0)_.addEventListener("dispose",wi),At=new Map,U.programs=At;let Wt=At.get(Et);if(Wt!==void 0){if(U.currentProgram===Wt&&U.lightsStateVersion===bt)return Xh(_,dt),Wt}else{if(dt.uniforms=Y.getUniforms(_),C!==null&&_.isNodeMaterial)C.build(_,B,dt);_.onBeforeCompile(dt,S),Wt=Y.acquireProgram(dt,Et),At.set(Et,Wt),U.uniforms=dt.uniforms}let Rt=U.uniforms;if(!_.isShaderMaterial&&!_.isRawShaderMaterial||_.clipping===!0)Rt.clippingPlanes=nt.uniform;if(Xh(_,dt),U.needsLights=zf(_),U.lightsStateVersion=bt,U.needsLights)Rt.ambientLightColor.value=F.state.ambient,Rt.lightProbe.value=F.state.probe,Rt.directionalLights.value=F.state.directional,Rt.directionalLightShadows.value=F.state.directionalShadow,Rt.spotLights.value=F.state.spot,Rt.spotLightShadows.value=F.state.spotShadow,Rt.rectAreaLights.value=F.state.rectArea,Rt.ltc_1.value=F.state.rectAreaLTC1,Rt.ltc_2.value=F.state.rectAreaLTC2,Rt.pointLights.value=F.state.point,Rt.pointLightShadows.value=F.state.pointShadow,Rt.hemisphereLights.value=F.state.hemi,Rt.directionalShadowMatrix.value=F.state.directionalShadowMatrix,Rt.spotLightMatrix.value=F.state.spotLightMatrix,Rt.spotLightMap.value=F.state.spotLightMap,Rt.pointShadowMatrix.value=F.state.pointShadowMatrix;return U.lightProbeGrid=E.state.lightProbeGridArray.length>0,U.currentProgram=Wt,U.uniformsList=null,Wt}function Wh(_){if(_.uniformsList===null){let D=_.currentProgram.getUniforms();_.uniformsList=Fs.seqWithValue(D.seq,_.uniforms)}return _.uniformsList}function Xh(_,D){let B=I.get(_);B.outputColorSpace=D.outputColorSpace,B.batching=D.batching,B.batchingColor=D.batchingColor,B.instancing=D.instancing,B.instancingColor=D.instancingColor,B.instancingMorph=D.instancingMorph,B.skinning=D.skinning,B.morphTargets=D.morphTargets,B.morphNormals=D.morphNormals,B.morphColors=D.morphColors,B.morphTargetsCount=D.morphTargetsCount,B.numClippingPlanes=D.numClippingPlanes,B.numIntersection=D.numClipIntersection,B.vertexAlphas=D.vertexAlphas,B.vertexTangents=D.vertexTangents,B.toneMapping=D.toneMapping}function Ff(_,D){if(_.length===0)return null;if(_.length===1)return _[0].texture!==null?_[0]:null;A.setFromMatrixPosition(D.matrixWorld);for(let B=0,U=_.length;B<U;B++){let F=_[B];if(F.texture!==null&&F.boundingBox.containsPoint(A))return F}return null}function Of(_,D,B,U,F){if(D.isScene!==!0)D=Be;z.resetTextureUnits();let ft=D.fog,bt=U.isMeshStandardMaterial||U.isMeshLambertMaterial||U.isMeshPhongMaterial?D.environment:null,dt=O===null?S.outputColorSpace:O.isXRRenderTarget===!0?O.texture.colorSpace:$t.workingColorSpace,Et=U.isMeshStandardMaterial||U.isMeshLambertMaterial&&!U.envMap||U.isMeshPhongMaterial&&!U.envMap,At=j.get(U.envMap||bt,Et),kt=U.vertexColors===!0&&!!B.attributes.color&&B.attributes.color.itemSize===4,Wt=!!B.attributes.tangent&&(!!U.normalMap||U.anisotropy>0),Rt=!!B.morphAttributes.position,le=!!B.morphAttributes.normal,we=!!B.morphAttributes.color,Se=Si;if(U.toneMapped){if(O===null||O.isXRRenderTarget===!0)Se=S.toneMapping}let ce=B.morphAttributes.position||B.morphAttributes.normal||B.morphAttributes.color,Ge=ce!==void 0?ce.length:0,yt=I.get(U),ri=E.state.lights;if(Qt===!0){if(Zt===!0||_!==et){let me=_===et&&U.id===Q;nt.setState(U,_,me)}}let te=!1;if(U.version===yt.__version){if(yt.needsLights&&yt.lightsStateVersion!==ri.state.version)te=!0;else if(yt.outputColorSpace!==dt)te=!0;else if(F.isBatchedMesh&&yt.batching===!1)te=!0;else if(!F.isBatchedMesh&&yt.batching===!0)te=!0;else if(F.isBatchedMesh&&yt.batchingColor===!0&&F.colorTexture===null)te=!0;else if(F.isBatchedMesh&&yt.batchingColor===!1&&F.colorTexture!==null)te=!0;else if(F.isInstancedMesh&&yt.instancing===!1)te=!0;else if(!F.isInstancedMesh&&yt.instancing===!0)te=!0;else if(F.isSkinnedMesh&&yt.skinning===!1)te=!0;else if(!F.isSkinnedMesh&&yt.skinning===!0)te=!0;else if(F.isInstancedMesh&&yt.instancingColor===!0&&F.instanceColor===null)te=!0;else if(F.isInstancedMesh&&yt.instancingColor===!1&&F.instanceColor!==null)te=!0;else if(F.isInstancedMesh&&yt.instancingMorph===!0&&F.morphTexture===null)te=!0;else if(F.isInstancedMesh&&yt.instancingMorph===!1&&F.morphTexture!==null)te=!0;else if(yt.envMap!==At)te=!0;else if(U.fog===!0&&yt.fog!==ft)te=!0;else if(yt.numClippingPlanes!==void 0&&(yt.numClippingPlanes!==nt.numPlanes||yt.numIntersection!==nt.numIntersection))te=!0;else if(yt.vertexAlphas!==kt)te=!0;else if(yt.vertexTangents!==Wt)te=!0;else if(yt.morphTargets!==Rt)te=!0;else if(yt.morphNormals!==le)te=!0;else if(yt.morphColors!==we)te=!0;else if(yt.toneMapping!==Se)te=!0;else if(yt.morphTargetsCount!==Ge)te=!0;else if(!!yt.lightProbeGrid!==E.state.lightProbeGridArray.length>0)te=!0}else te=!0,yt.__version=U.version;let ci=yt.currentProgram;if(te===!0){if(ci=$s(U,D,F),C&&U.isNodeMaterial)C.onUpdateProgram(U,ci,yt)}let Ei=!1,Yi=!1,Dn=!1,ue=ci.getUniforms(),Ee=yt.uniforms;if(v.useProgram(ci.program))Ei=!0,Yi=!0,Dn=!0;if(U.id!==Q)Q=U.id,Yi=!0;if(yt.needsLights){let me=Ff(E.state.lightProbeGridArray,F);if(yt.lightProbeGrid!==me)yt.lightProbeGrid=me,Yi=!0}if(Ei||et!==_){if(v.buffers.depth.getReversed()&&_.reversedDepth!==!0)_._reversedDepth=!0,_.updateProjectionMatrix();ue.setValue(N,"projectionMatrix",_.projectionMatrix),ue.setValue(N,"viewMatrix",_.matrixWorldInverse);let $i=ue.map.cameraPosition;if($i!==void 0)$i.setValue(N,li.setFromMatrixPosition(_.matrixWorld));if(xe.logarithmicDepthBuffer)ue.setValue(N,"logDepthBufFC",2/(Math.log(_.far+1)/Math.LN2));if(U.isMeshPhongMaterial||U.isMeshToonMaterial||U.isMeshLambertMaterial||U.isMeshBasicMaterial||U.isMeshStandardMaterial||U.isShaderMaterial)ue.setValue(N,"isOrthographic",_.isOrthographicCamera===!0);if(et!==_)et=_,Yi=!0,Dn=!0}if(yt.needsLights){if(ri.state.directionalShadowMap.length>0)ue.setValue(N,"directionalShadowMap",ri.state.directionalShadowMap,z);if(ri.state.spotShadowMap.length>0)ue.setValue(N,"spotShadowMap",ri.state.spotShadowMap,z);if(ri.state.pointShadowMap.length>0)ue.setValue(N,"pointShadowMap",ri.state.pointShadowMap,z)}if(F.isSkinnedMesh){ue.setOptional(N,F,"bindMatrix"),ue.setOptional(N,F,"bindMatrixInverse");let me=F.skeleton;if(me){if(me.boneTexture===null)me.computeBoneTexture();ue.setValue(N,"boneTexture",me.boneTexture,z)}}if(F.isBatchedMesh){if(ue.setOptional(N,F,"batchingTexture"),ue.setValue(N,"batchingTexture",F._matricesTexture,z),ue.setOptional(N,F,"batchingIdTexture"),ue.setValue(N,"batchingIdTexture",F._indirectTexture,z),ue.setOptional(N,F,"batchingColorTexture"),F._colorsTexture!==null)ue.setValue(N,"batchingColorTexture",F._colorsTexture,z)}let Zi=B.morphAttributes;if(Zi.position!==void 0||Zi.normal!==void 0||Zi.color!==void 0)ie.update(F,B,ci);if(Yi||yt.receiveShadow!==F.receiveShadow)yt.receiveShadow=F.receiveShadow,ue.setValue(N,"receiveShadow",F.receiveShadow);if((U.isMeshStandardMaterial||U.isMeshLambertMaterial||U.isMeshPhongMaterial)&&U.envMap===null&&D.environment!==null)Ee.envMapIntensity.value=D.environmentIntensity;if(Ee.dfgLUT!==void 0)Ee.dfgLUT.value=o_();if(Yi){if(ue.setValue(N,"toneMappingExposure",S.toneMappingExposure),yt.needsLights)Bf(Ee,Dn);if(ft&&U.fog===!0)mt.refreshFogUniforms(Ee,ft);if(mt.refreshMaterialUniforms(Ee,U,xt,rt,E.state.transmissionRenderTarget[_.id]),yt.needsLights&&yt.lightProbeGrid){let me=yt.lightProbeGrid;Ee.probesSH.value=me.texture,Ee.probesMin.value.copy(me.boundingBox.min),Ee.probesMax.value.copy(me.boundingBox.max),Ee.probesResolution.value.copy(me.resolution)}Fs.upload(N,Wh(yt),Ee,z)}if(U.isShaderMaterial&&U.uniformsNeedUpdate===!0)Fs.upload(N,Wh(yt),Ee,z),U.uniformsNeedUpdate=!1;if(U.isSpriteMaterial)ue.setValue(N,"center",F.center);if(ue.setValue(N,"modelViewMatrix",F.modelViewMatrix),ue.setValue(N,"normalMatrix",F.normalMatrix),ue.setValue(N,"modelMatrix",F.matrixWorld),U.uniformsGroups!==void 0){let me=U.uniformsGroups;for(let $i=0,Un=me.length;$i<Un;$i++){let qh=me[$i];gt.update(qh,ci),gt.bind(qh,ci)}}return ci}function Bf(_,D){_.ambientLightColor.needsUpdate=D,_.lightProbe.needsUpdate=D,_.directionalLights.needsUpdate=D,_.directionalLightShadows.needsUpdate=D,_.pointLights.needsUpdate=D,_.pointLightShadows.needsUpdate=D,_.spotLights.needsUpdate=D,_.spotLightShadows.needsUpdate=D,_.rectAreaLights.needsUpdate=D,_.hemisphereLights.needsUpdate=D}function zf(_){return _.isMeshLambertMaterial||_.isMeshToonMaterial||_.isMeshPhongMaterial||_.isMeshStandardMaterial||_.isShadowMaterial||_.isShaderMaterial&&_.lights===!0}if(this.getActiveCubeFace=function(){return q},this.getActiveMipmapLevel=function(){return W},this.getRenderTarget=function(){return O},this.setRenderTargetTextures=function(_,D,B){let U=I.get(_);if(U.__autoAllocateDepthBuffer=_.resolveDepthBuffer===!1,U.__autoAllocateDepthBuffer===!1)U.__useRenderToTexture=!1;I.get(_.texture).__webglTexture=D,I.get(_.depthTexture).__webglTexture=U.__autoAllocateDepthBuffer?void 0:B,U.__hasExternalTextures=!0},this.setRenderTargetFramebuffer=function(_,D){let B=I.get(_);B.__webglFramebuffer=D,B.__useDefaultFramebuffer=D===void 0},this.setRenderTarget=function(_,D=0,B=0){O=_,q=D,W=B;let U=null,F=!1,ft=!1;if(_){let dt=I.get(_);if(dt.__useDefaultFramebuffer!==void 0){v.bindFramebuffer(N.FRAMEBUFFER,dt.__webglFramebuffer),lt.copy(_.viewport),wt.copy(_.scissor),Mt=_.scissorTest,v.viewport(lt),v.scissor(wt),v.setScissorTest(Mt),Q=-1;return}else if(dt.__webglFramebuffer===void 0)z.setupRenderTarget(_);else if(dt.__hasExternalTextures)z.rebindTextures(_,I.get(_.texture).__webglTexture,I.get(_.depthTexture).__webglTexture);else if(_.depthBuffer){let kt=_.depthTexture;if(dt.__boundDepthTexture!==kt){if(kt!==null&&I.has(kt)&&(_.width!==kt.image.width||_.height!==kt.image.height))throw Error("THREE.WebGLRenderer: Attached DepthTexture is initialized to the incorrect size.");z.setupDepthRenderbuffer(_)}}let Et=_.texture;if(Et.isData3DTexture||Et.isDataArrayTexture||Et.isCompressedArrayTexture)ft=!0;let At=I.get(_).__webglFramebuffer;if(_.isWebGLCubeRenderTarget){if(Array.isArray(At[D]))U=At[D][B];else U=At[D];F=!0}else if(_.samples>0&&z.useMultisampledRTT(_)===!1)U=I.get(_).__webglMultisampledFramebuffer;else if(Array.isArray(At))U=At[B];else U=At;lt.copy(_.viewport),wt.copy(_.scissor),Mt=_.scissorTest}else lt.copy(jt).multiplyScalar(xt).floor(),wt.copy(qt).multiplyScalar(xt).floor(),Mt=Yt;if(B!==0)U=G;if(v.bindFramebuffer(N.FRAMEBUFFER,U))v.drawBuffers(_,U);if(v.viewport(lt),v.scissor(wt),v.setScissorTest(Mt),F){let dt=I.get(_.texture);N.framebufferTexture2D(N.FRAMEBUFFER,N.COLOR_ATTACHMENT0,N.TEXTURE_CUBE_MAP_POSITIVE_X+D,dt.__webglTexture,B)}else if(ft){let dt=D;for(let Et=0;Et<_.textures.length;Et++){let At=I.get(_.textures[Et]);N.framebufferTextureLayer(N.FRAMEBUFFER,N.COLOR_ATTACHMENT0+Et,At.__webglTexture,B,dt)}}else if(_!==null&&B!==0){let dt=I.get(_.texture);N.framebufferTexture2D(N.FRAMEBUFFER,N.COLOR_ATTACHMENT0,N.TEXTURE_2D,dt.__webglTexture,B)}Q=-1},this.readRenderTargetPixels=function(_,D,B,U,F,ft,bt,dt=0){if(!(_&&_.isWebGLRenderTarget)){Dt("WebGLRenderer.readRenderTargetPixels: renderTarget is not THREE.WebGLRenderTarget.");return}let Et=I.get(_).__webglFramebuffer;if(_.isWebGLCubeRenderTarget&&bt!==void 0)Et=Et[bt];if(Et){v.bindFramebuffer(N.FRAMEBUFFER,Et);try{let At=_.textures[dt],{format:kt,type:Wt}=At;if(_.textures.length>1)N.readBuffer(N.COLOR_ATTACHMENT0+dt);if(!xe.textureFormatReadable(kt)){Dt("WebGLRenderer.readRenderTargetPixels: renderTarget is not in RGBA or implementation defined format.");return}if(!xe.textureTypeReadable(Wt)){Dt("WebGLRenderer.readRenderTargetPixels: renderTarget is not in UnsignedByteType or implementation defined type.");return}if(D>=0&&D<=_.width-U&&(B>=0&&B<=_.height-F))N.readPixels(D,B,U,F,X.convert(kt),X.convert(Wt),ft)}finally{let At=O!==null?I.get(O).__webglFramebuffer:null;v.bindFramebuffer(N.FRAMEBUFFER,At)}}},this.readRenderTargetPixelsAsync=async function(_,D,B,U,F,ft,bt,dt=0){if(!(_&&_.isWebGLRenderTarget))throw Error("THREE.WebGLRenderer.readRenderTargetPixels: renderTarget is not THREE.WebGLRenderTarget.");let Et=I.get(_).__webglFramebuffer;if(_.isWebGLCubeRenderTarget&&bt!==void 0)Et=Et[bt];if(Et)if(D>=0&&D<=_.width-U&&(B>=0&&B<=_.height-F)){v.bindFramebuffer(N.FRAMEBUFFER,Et);let At=_.textures[dt],{format:kt,type:Wt}=At;if(_.textures.length>1)N.readBuffer(N.COLOR_ATTACHMENT0+dt);if(!xe.textureFormatReadable(kt))throw Error("THREE.WebGLRenderer.readRenderTargetPixelsAsync: renderTarget is not in RGBA or implementation defined format.");if(!xe.textureTypeReadable(Wt))throw Error("THREE.WebGLRenderer.readRenderTargetPixelsAsync: renderTarget is not in UnsignedByteType or implementation defined type.");let Rt=N.createBuffer();N.bindBuffer(N.PIXEL_PACK_BUFFER,Rt),N.bufferData(N.PIXEL_PACK_BUFFER,ft.byteLength,N.STREAM_READ),N.readPixels(D,B,U,F,X.convert(kt),X.convert(Wt),0);let le=O!==null?I.get(O).__webglFramebuffer:null;v.bindFramebuffer(N.FRAMEBUFFER,le);let we=N.fenceSync(N.SYNC_GPU_COMMANDS_COMPLETE,0);return N.flush(),await yu(N,we,4),N.bindBuffer(N.PIXEL_PACK_BUFFER,Rt),N.getBufferSubData(N.PIXEL_PACK_BUFFER,0,ft),N.deleteBuffer(Rt),N.deleteSync(we),ft}else throw Error("THREE.WebGLRenderer.readRenderTargetPixelsAsync: requested read bounds are out of range.")},this.copyFramebufferToTexture=function(_,D=null,B=0){let U=Math.pow(2,-B),F=Math.floor(_.image.width*U),ft=Math.floor(_.image.height*U),bt=D!==null?D.x:0,dt=D!==null?D.y:0;z.setTexture2D(_,0),N.copyTexSubImage2D(N.TEXTURE_2D,B,0,0,bt,dt,F,ft),v.unbindTexture()},this.copyTextureToTexture=function(_,D,B=null,U=null,F=0,ft=0){let bt,dt,Et,At,kt,Wt,Rt,le,we,Se=_.isCompressedTexture?_.mipmaps[ft]:_.image;if(B!==null)bt=B.max.x-B.min.x,dt=B.max.y-B.min.y,Et=B.isBox3?B.max.z-B.min.z:1,At=B.min.x,kt=B.min.y,Wt=B.isBox3?B.min.z:0;else{let Ee=Math.pow(2,-F);if(bt=Math.floor(Se.width*Ee),dt=Math.floor(Se.height*Ee),_.isDataArrayTexture)Et=Se.depth;else if(_.isData3DTexture)Et=Math.floor(Se.depth*Ee);else Et=1;At=0,kt=0,Wt=0}if(U!==null)Rt=U.x,le=U.y,we=U.z;else Rt=0,le=0,we=0;let ce=X.convert(D.format),Ge=X.convert(D.type),yt;if(D.isData3DTexture)z.setTexture3D(D,0),yt=N.TEXTURE_3D;else if(D.isDataArrayTexture||D.isCompressedArrayTexture)z.setTexture2DArray(D,0),yt=N.TEXTURE_2D_ARRAY;else z.setTexture2D(D,0),yt=N.TEXTURE_2D;v.activeTexture(N.TEXTURE0),v.pixelStorei(N.UNPACK_FLIP_Y_WEBGL,D.flipY),v.pixelStorei(N.UNPACK_PREMULTIPLY_ALPHA_WEBGL,D.premultiplyAlpha),v.pixelStorei(N.UNPACK_ALIGNMENT,D.unpackAlignment);let ri=v.getParameter(N.UNPACK_ROW_LENGTH),te=v.getParameter(N.UNPACK_IMAGE_HEIGHT),ci=v.getParameter(N.UNPACK_SKIP_PIXELS),Ei=v.getParameter(N.UNPACK_SKIP_ROWS),Yi=v.getParameter(N.UNPACK_SKIP_IMAGES);v.pixelStorei(N.UNPACK_ROW_LENGTH,Se.width),v.pixelStorei(N.UNPACK_IMAGE_HEIGHT,Se.height),v.pixelStorei(N.UNPACK_SKIP_PIXELS,At),v.pixelStorei(N.UNPACK_SKIP_ROWS,kt),v.pixelStorei(N.UNPACK_SKIP_IMAGES,Wt);let Dn=_.isDataArrayTexture||_.isData3DTexture,ue=D.isDataArrayTexture||D.isData3DTexture;if(_.isDepthTexture){let Ee=I.get(_),Zi=I.get(D),me=I.get(Ee.__renderTarget),$i=I.get(Zi.__renderTarget);v.bindFramebuffer(N.READ_FRAMEBUFFER,me.__webglFramebuffer),v.bindFramebuffer(N.DRAW_FRAMEBUFFER,$i.__webglFramebuffer);for(let Un=0;Un<Et;Un++){if(Dn)N.framebufferTextureLayer(N.READ_FRAMEBUFFER,N.COLOR_ATTACHMENT0,I.get(_).__webglTexture,F,Wt+Un),N.framebufferTextureLayer(N.DRAW_FRAMEBUFFER,N.COLOR_ATTACHMENT0,I.get(D).__webglTexture,ft,we+Un);N.blitFramebuffer(At,kt,bt,dt,Rt,le,bt,dt,N.DEPTH_BUFFER_BIT,N.NEAREST)}v.bindFramebuffer(N.READ_FRAMEBUFFER,null),v.bindFramebuffer(N.DRAW_FRAMEBUFFER,null)}else if(F!==0||_.isRenderTargetTexture||I.has(_)){let Ee=I.get(_),Zi=I.get(D);v.bindFramebuffer(N.READ_FRAMEBUFFER,J),v.bindFramebuffer(N.DRAW_FRAMEBUFFER,k);for(let me=0;me<Et;me++){if(Dn)N.framebufferTextureLayer(N.READ_FRAMEBUFFER,N.COLOR_ATTACHMENT0,Ee.__webglTexture,F,Wt+me);else N.framebufferTexture2D(N.READ_FRAMEBUFFER,N.COLOR_ATTACHMENT0,N.TEXTURE_2D,Ee.__webglTexture,F);if(ue)N.framebufferTextureLayer(N.DRAW_FRAMEBUFFER,N.COLOR_ATTACHMENT0,Zi.__webglTexture,ft,we+me);else N.framebufferTexture2D(N.DRAW_FRAMEBUFFER,N.COLOR_ATTACHMENT0,N.TEXTURE_2D,Zi.__webglTexture,ft);if(F!==0)N.blitFramebuffer(At,kt,bt,dt,Rt,le,bt,dt,N.COLOR_BUFFER_BIT,N.NEAREST);else if(ue)N.copyTexSubImage3D(yt,ft,Rt,le,we+me,At,kt,bt,dt);else N.copyTexSubImage2D(yt,ft,Rt,le,At,kt,bt,dt)}v.bindFramebuffer(N.READ_FRAMEBUFFER,null),v.bindFramebuffer(N.DRAW_FRAMEBUFFER,null)}else if(ue)if(_.isDataTexture||_.isData3DTexture)N.texSubImage3D(yt,ft,Rt,le,we,bt,dt,Et,ce,Ge,Se.data);else if(D.isCompressedArrayTexture)N.compressedTexSubImage3D(yt,ft,Rt,le,we,bt,dt,Et,ce,Se.data);else N.texSubImage3D(yt,ft,Rt,le,we,bt,dt,Et,ce,Ge,Se);else if(_.isDataTexture)N.texSubImage2D(N.TEXTURE_2D,ft,Rt,le,bt,dt,ce,Ge,Se.data);else if(_.isCompressedTexture)N.compressedTexSubImage2D(N.TEXTURE_2D,ft,Rt,le,Se.width,Se.height,ce,Se.data);else N.texSubImage2D(N.TEXTURE_2D,ft,Rt,le,bt,dt,ce,Ge,Se);if(v.pixelStorei(N.UNPACK_ROW_LENGTH,ri),v.pixelStorei(N.UNPACK_IMAGE_HEIGHT,te),v.pixelStorei(N.UNPACK_SKIP_PIXELS,ci),v.pixelStorei(N.UNPACK_SKIP_ROWS,Ei),v.pixelStorei(N.UNPACK_SKIP_IMAGES,Yi),ft===0&&D.generateMipmaps)N.generateMipmap(yt);v.unbindTexture()},this.initRenderTarget=function(_){if(I.get(_).__webglFramebuffer===void 0)z.setupRenderTarget(_)},this.initTexture=function(_){if(_.isCubeTexture)z.setTextureCube(_,0);else if(_.isData3DTexture)z.setTexture3D(_,0);else if(_.isDataArrayTexture||_.isCompressedArrayTexture)z.setTexture2DArray(_,0);else z.setTexture2D(_,0);v.unbindTexture()},this.resetState=function(){q=0,W=0,O=null,v.reset(),at.reset()},typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("observe",{detail:this}))}get coordinateSystem(){return qo}get outputColorSpace(){return this._outputColorSpace}set outputColorSpace(t){this._outputColorSpace=t;let e=this.getContext();e.drawingBufferColorSpace=$t._getDrawingBufferColorSpace(t),e.unpackColorSpace=$t._getUnpackColorSpace()}}var{PI:gi,abs:Jt,atan2:xi,ceil:od,cos:zt,exp:ke,floor:hn,hypot:Ht,max:vt,min:St,random:oe,round:as,sign:se,sin:tt,sqrt:_e}=Math,Kt=gi*2,Je=15,pt=(t,e=0,i=1)=>St(i,vt(e,t)),ti=(t,e,i)=>t+(e-t)*i,Me=(t,e,i,n)=>t+(e-t)*(1-ke(-i*n)),Os=(t)=>t-hn(t),ei=(t)=>xi(tt(t),zt(t)),os=(t)=>t[hn(oe()*t.length)],ye=(t)=>(oe()-0.5)*2*t,ii=(t,e)=>t+oe()*(e-t);function ni(t,e,i){let n=pt((i-t)/(e-t));return n*n*(3-2*n)}function Pl(t,e){return(tt(t*1.1+e*7.3)+tt(t*1.93+e*3.1)*0.6+tt(t*0.47+e*5.7))/2.6}class Bs{constructor(t,e,i=0){let n=Kt*t;this.pull=n*n,this.drag=2*(1-e)*n,this.value=i,this.velocity=0}step(t,e){let i=(t-this.value)*this.pull*e;return this.velocity=(this.velocity+i)/(1+this.drag*e+this.pull*e*e),this.value+=this.velocity*e,this.value}kick(t){this.velocity+=t}}var l_=new Xe,h_=new ae,c_=new Ut;function ld([t,e,i],n,s){if(!n)return(o,l,h)=>s(o-t,l-e,h-i);let r=h_.setFromEuler(l_.set(...n)).invert(),a=c_.makeRotationFromQuaternion(r).elements.slice();return(o,l,h)=>{let u=o-t,d=l-e,c=h-i;return s(a[0]*u+a[4]*d+a[8]*c,a[1]*u+a[5]*d+a[9]*c,a[2]*u+a[6]*d+a[10]*c)}}function u_([t,e,i],n){let s=St(t,e,i);return(r,a,o)=>{let l=1+n*pt(a/e,-1,1),h=t*l,u=i*l,d=r/h,c=a/e,p=o/u,y=Ht(d,c,p),M=Ht(d/h,c/e,p/u);return M<0.000001?-s:y*(y-1)/M}}function d_([t,e,i],n){let s=St(t,e,i),r=n-1;return(a,o,l)=>{let h=Jt(a)/t,u=Jt(o)/e,d=Jt(l)/i,c=(h**n+u**n+d**n)**(1/n);if(c<0.000001)return-s;let p=c**-r;return(c-1)/Ht(h**r*p/t,u**r*p/e,d**r*p/i)}}var zs=(t)=>Array.isArray(t)?t:[t,t,t];function hd({at:t,r:e,turn:i,taper:n=0,soft:s=2}){return ld(t,i,s===2?u_(zs(e),n):d_(zs(e),s))}function cd({at:t,size:[e,i],flat:n=1}){return ld(t,null,(s,r,a)=>{let o=Ht(s,a)-e,l=r/n,h=Ht(o,l),u=Ht(o,l/n);return u<0.000001?-i*n:(h-i)*h/u})}var f_=(t,e,i,n)=>Ht(t,e,i)-n;function p_({along:t,by:e}){let[i,n,s]=new w(...t).normalize().toArray(),r=1/e-1;return(a,o,l,h)=>{let u=(a*i+o*n+l*s)*r,d=a+i*u,c=o+n*u,p=l+s*u,y=Ht(d,c,p),M=(d*i+c*n+p*s)*r,m=Ht(d+i*M,c+n*M,p+s*M);return m<0.000001?-h:(y-h)*y/m}}function m_(t,e){return t.slice(0,-1).map((i,n)=>{let s=i.map((r,a)=>t[n+1][a]-r);return[...i,...s,1/(s[0]**2+s[1]**2+s[2]**2||1),e[n],e[n+1]-e[n]]})}function ud({points:t,radii:e,flat:i}){let n=m_(t,e),s=i?p_(i):f_;return(r,a,o,l)=>{let h=1e9,u=0;for(let d=0;d<n.length;d++){let c=n[d],p=r-c[0],y=a-c[1],M=o-c[2],m=pt((p*c[3]+y*c[4]+M*c[5])*c[6]),f=s(p-c[3]*m,y-c[4]*m,M-c[5]*m,c[7]+c[8]*m);if(f<h)h=f,u=(d+m)/n.length}if(l)l.t=u;return h}}function g_(t,e){let i=e*(t.length-1),n=St(t.length-2,hn(i)),s=i-n,r=t[n],a=t[n+1],o=t[n-1]??2*r-a,l=t[n+2]??2*a-r;return vt(0.008,r+0.5*s*(a-o+s*(2*o-5*r+4*a-l+s*(3*(r-a)+l-o))))}function Il(t,e,i){if(t.length===2)return{points:t,radii:e};let n=new Vr(t.map((r)=>new w(...r)),!1,"centripetal"),s=Array.from({length:i+1},(r,a)=>a/i);return{points:s.map((r)=>n.getPoint(r).toArray()),radii:s.map((r)=>g_(e,r))}}function jr(t,[e,i,n],s=0.004){let r=t(e+s,i,n)-t(e-s,i,n),a=t(e,i+s,n)-t(e,i-s,n),o=t(e,i,n+s)-t(e,i,n-s),l=Ht(r,a,o)||1;return[r/l,a/l,o/l,l/(2*s)]}var x_=[0.4,1],__=[-0.15,0.45];function dd(t,e,i){let n=vt(i-Jt(t-e),0)/i;return St(t,e)-n*n*i*0.25}function y_(t,{cut:e,melt:i},n){if(e)return-dd(-t,n,i);return t>900?St(t,n):dd(t,n,i)}function v_(t){return[0,1,2].map((e)=>t.reduce((i,n)=>i+n[e],0)/t.length)}class Xi{constructor(){this.bones=[],this.layers=[],this.ropes=[],this.paints=[],this.layer("body","#ffffff")}bone(t,e,i){return this.bones.push({name:t,parent:e,at:i}),t}at(t){return this.bones.find((e)=>e.name===t).at}layer(t,e,i){let n=this.layers.find((s)=>s.name===t);if(!n)n={name:t,parts:[],line:1,shine:!1,keep:!1},this.layers.push(n);return this.now=Object.assign(n,{color:e},i),this}add(t){return this.now.parts.push(t),this}ball(t,e,i,{melt:n=0.16,cut:s=!1,...r}={}){let a=vt(...zs(i))*(1+Jt(r.taper??0))*(r.soft?1.5:1);return this.add({field:hd({at:e,r:i,...r}),melt:n,cut:s,bones:t&&[t],at:e,reach:a})}ring(t,e,i,{melt:n=0.1,flat:s}={}){return this.add({field:cd({at:e,size:i,flat:s}),melt:n,bones:t&&[t],at:e,reach:i[0]+i[1]})}rope(t,e,i,{melt:n=0.12,flat:s,count:r=28}={}){let a=Il(e,i,r),o=v_(a.points),l=vt(...a.points.map(([h,u,d],c)=>Ht(h-o[0],u-o[1],d-o[2])+a.radii[c]));return this.add({field:ud({...a,flat:s}),melt:n,bones:t,at:o,reach:l})}limb(t,e,i,n){let s=!!t?.[1]?.startsWith("foot"),r=s?[this.bone(`shin${t[1].slice(4)}`,t[0],e[0]),t[1]]:t;return this.rope(r,e,i,n),this.now.parts.at(-1).blend=s?x_:__,this}swing(t,e,i,{parent:n,bones:s=3,stiff:r=1,drag:a=0.4,...o}){let l=Il(e,i,32),h=(l.points.length-1)/s,u=[];for(let d=0;d<s;d++)u.push(this.bone(`${t}${d}`,u.at(-1)??n,l.points[as(d*h)]));return this.ropes.push({name:t,bones:u,tip:l.points.at(-1),stiff:r,drag:a}),this.rope(u,e,i,{count:32,...o})}both(t){return t(1,"L"),t(-1,"R"),this}paint(t,e,i,{fur:n,turn:s,both:r=!1,spots:a,on:o="body"}={}){return this.paints.push({color:t,at:e,r:zs(i),fur:n,turn:s,both:r,spots:a,on:o}),this}field({parts:t}=this.layers[0]){return(e,i,n)=>{let s=1000;for(let r of t){let a=Ht(e-r.at[0],i-r.at[1],n-r.at[2])-r.reach;if(r.cut||a<=s+r.melt)s=y_(s,r,r.field(e,i,n))}return s}}surface(t,e){let i=this.field(),n=new w(...e).normalize(),s=new w(...t).addScaledVector(n,2.4);for(let r=0;r<90;r++){let a=i(s.x,s.y,s.z);if(a<0.0008)break;s.addScaledVector(n,-a*0.7)}return{at:s.toArray(),normal:jr(i,s.toArray())}}}var fd=new w(0,1,0),b_=new w(0,0,1),Qr=([t,e,i])=>new w(t,e,i),ta=(t,e)=>[tt(t)*zt(e),tt(e),zt(t)*zt(e)];function md(t,e){let i=Qr(t).lerp(b_,e).normalize(),n=fd.clone().addScaledVector(i,-fd.dot(i)).normalize();return{n:i,v:n,u:n.clone().cross(i)}}function S_(t,{from:e,mouth:i}){return t.surface(i.from??e,ta(0,i.pitch))}function pd(t,{from:e,eyes:i},n){let[s,r,a]=i.from??e,{at:o,normal:l}=t.surface([s*n,r,a],ta(i.yaw*n,i.pitch)),{n:h,u,v:d}=md(l,i.flat??0.7),c=(i.roll??0)*n;return{at:o,n:h,u:u.applyAxisAngle(h,c),v:d.applyAxisAngle(h,c)}}function M_(t,{from:e,mouth:i},{at:n,n:s,v:r}){let a=0.05;for(let o=0.05;o<1.5;o+=0.05){let l=t.surface(i.from??e,ta(0,i.pitch-o));if(Qr(l.normal).dot(s)<0.7)break;a=vt(a,-Qr(l.at).sub(Qr(n)).dot(r))}return a}function w_(t,e){let{width:i,wrap:n,deep:s}=e.mouth,{at:r,normal:a}=S_(t,e),o={at:r,...md(a,0.7)};return{...o,wrap:n,hinge:[r[1]+0.05,r[2]-0.45],deep:pt(M_(t,e,o)-0.2*i,0.55*s,s)}}function gd(t,e){let{from:i,mouth:n,beak:s,cheeks:r}=e,a=n?w_(t,e):null;return{eyes:[pd(t,e,1),pd(t,e,-1)],lips:a,mouth:a?.at??s,cheek:t.surface(i,ta(r.yaw,r.pitch)).at}}var vd=["hips","chest","head"],E_=0.015,xd=0.0001,Nl=-9,T_=new w,A_=new w,ea=new w,Ll=new w,cn=new w,ks=new w,_d=new w,ia=new w,R_=new w,Gs=new ae,yd=new ae;function C_(t,e){let i=t.layers[0].parts.filter(({cut:n,bones:s})=>!n&&s?.length===1&&s[0]===e);if(!i.length)return[];return[{name:e,at:t.at(e),field:(n,s,r)=>i.reduce((a,o)=>St(a,o.field(n,s,r)),1000)}]}var bd=(t)=>vd.flatMap((e)=>C_(t,e)),Sd=(t,e)=>Ht(t[0]-e[0],t[1]-e[1],t[2]-e[2]),P_=(t)=>!vd.includes(t)&&!t.startsWith("foot");function I_({skinIndex:t,skinWeight:e},i){let n=e.array.subarray(i*4,i*4+4),s=vt(...n);return{weight:s,bone:t.array[i*4+n.indexOf(s)]}}function L_(t,e,{name:i,at:n}){if(P_(i)&&Sd(n,t.at(i))<0.14)return null;let s=e.map((o)=>o.name===i?Nl:o.field(...n)),r=St(9,...s.filter((o)=>o!==Nl)),a=i==="hips"||i==="chest";if(r<-0.02&&!a)return null;return{at:n,near:a?n[1]:r,room:s.map((o)=>St(0,o)),gap:9}}function N_(t,{attributes:e},i){let n=t.bones.map((a)=>a.name),{position:s}=e,r=new Map;for(let a=0;a<s.count;a++){let{weight:o,bone:l}=I_(e,a),h=n[l];if(o<0.72||h.startsWith("shin"))continue;let u=L_(t,i,{name:h,at:[s.getX(a),s.getY(a),s.getZ(a)]});if(!u)continue;if(!r.has(h))r.set(h,[]);r.get(h).push(u)}return r}function D_(t,e,i){let n=[],s=({gap:a,near:o})=>a/(0.25+vt(0,o)),r=t.reduce((a,o)=>o.near<a.near?o:a);while(n.length<e&&r.gap>0.03){let{at:a,room:o}=r;n.push({at:new w(...a).sub(i),room:o});for(let l of t)l.gap=St(l.gap,Sd(l.at,a));r=t.reduce((l,h)=>s(h)>s(l)?h:l)}return n}function Md(t,e,i){let n=[...N_(t,e,i)];return Object.fromEntries(n.map(([s,r])=>[s,D_(r,s==="head"?16:7,new w(...t.at(s)))]))}class Dl{constructor(t,e){this.solids=t.map((i)=>({...i,bone:e[i.name],back:new Ut}))}read(t){for(let{name:e,bone:i,back:n}of this.solids)if(!t||e===t)n.copy(i.matrixWorld).invert()}push(t,e){return this.solids.forEach((i,n)=>{if(e[n]===Nl)return;let s=T_.copy(t).applyMatrix4(i.back).toArray().map((h,u)=>h+i.at[u]),r=e[n]-i.field(...s);if(r<=0)return;let[a,o,l]=jr(i.field,s,0.01);t.addScaledVector(A_.set(a,o,l).transformDirection(i.bone.matrixWorld),r)}),t.y=vt(t.y,E_),t}worst(t,e){let i=xd;for(let{at:n,room:s}of e){ea.copy(n).applyMatrix4(t.matrixWorld),this.push(Ll.copy(ea),s);let r=Ll.distanceTo(ea);if(r<=i)continue;i=r,cn.copy(ea),ks.copy(Ll)}return i>xd}bend(t,e){let i=0;_d.setFromMatrixPosition(t.matrixWorld),ia.set(0,0,0);for(let{at:n,room:s}of e){if(cn.copy(n).applyMatrix4(t.matrixWorld),this.push(ks.copy(cn),s).sub(cn),ks.lengthSq()<0.00000001)continue;cn.sub(_d),ia.add(R_.crossVectors(cn,ks)),i+=cn.lengthSq()}return i&&St(0.5,ia.length()/i*1.25)}turn(t,e=[]){for(let i=0;;i++){let n=this.bend(t,e);if(n<0.001||i>4)return i>0;t.parent.getWorldQuaternion(Gs),yd.setFromAxisAngle(ia.normalize(),n),t.quaternion.premultiply(Gs).premultiply(yd).premultiply(Gs.invert()),t.updateMatrixWorld(!0)}}shift(t,e=[]){for(let i=0;i<2&&this.worst(t,e);i++)t.parent.getWorldQuaternion(Gs),t.position.add(ks.sub(cn).applyQuaternion(Gs.invert())),t.updateMatrixWorld(!0)}}var wd=0.04;function U_(t){let e=new Xi;for(let[i,n,s]of t.bones)e.bone(i,n,s);return t.body(e),t.marks(e),e}function Ul(t){let e=t.sort((s,r)=>s-r),[i,n]=[wd,1-wd].map((s)=>e[hn(s*(e.length-1))]);return{half:(n-i)/2,middle:(i+n)/2,high:n}}function F_([t,e,i],{position:n,aHead:s}){let r=Array.from(s.array.keys()).filter((d)=>s.array[d]>0.5),a=Ul(r.map((d)=>n.getX(d)-t)),o=Ul(r.map((d)=>n.getY(d)-e)),l=Ul(r.map((d)=>n.getZ(d)-i)),h=[a.half,o.half,l.half],u=new Ut().makeTranslation(0,o.middle,l.middle).scale(new w(...h));return{y:o.middle,z:l.middle,half:h,front:i+l.high,box:u}}function Ed(t,e){let i=U_(t),n=bd(i);return{clay:i,geometry:e,solids:n,face:t.face,seats:gd(i,t.face),skull:F_(i.at("head"),e.attributes),feelers:Md(i,e,n)}}var O_=1.1,B_=1.5,z_=["pizza","cupcake","cookie"],k_={pat:({pet:t},{count:e})=>t.pat(e),ball:(t)=>t.pet.play(t.world.ball({x:t.spot(O_)})),trick:({pet:t})=>t.trick(),snack:(t,{snack:e,by:i})=>t.serve(e,i)};class Fl{constructor(t,{lively:e,instant:i}){this.world=t,this.lively=e,this.instant=i,this.pet=null,this.now=null,this.busy=!0,this.fresh=!1,this.gifts=[],this.clicks=new Map}enter(t){let e=this.pet,i=e&&e.x<0?1:-1;if(this.now?.bits)this.gifts.unshift(this.now);if(this.now=null,this.sweep(),e)this.dismiss(e,-i);if(this.pet=this.world.add(t),this.fresh=!0,t.free=()=>this.next(),!this.lively)return this.next();this.busy=!0,t.run(t.arrive(i))}dismiss(t,e){if(t.free=()=>{},this.lively)t.run(t.leave(e));else this.world.remove(t)}sweep(){for(let t of[...this.world.things])t.clear()}ask(t){let e={count:1,...t};if(this.instant)this.replace(e);else this.queue(e);if(!this.busy)this.next()}replace(t){if(this.clicks.clear(),this.clicks.set(t.act,t),!this.now)return;this.sweep(),this.busy=!1}queue(t){if(t.bits){this.gifts.push(t);return}let e=this.clicks.get(t.act);if(e)e.count+=t.count;else this.clicks.set(t.act,t)}next(){let t=this.now;this.now=null,this.busy=!0,t?.done?.();let e=this.gifts.shift()??this.clicked();if(e)this.play(e);else this.rest()}clicked(){let[t]=this.clicks.values();if(t)this.clicks.delete(t.act);return t}play(t){this.now=t,this.fresh=!1,this.pet.run(k_[t.act](this,t)),t.started?.()}rest(){let{pet:t,fresh:e}=this;if(this.busy=!1,this.fresh=!1,this.lively)t.run(e?t.hello():t.life())}serve(t,e){let i=e&&`${e}!`,n=(s)=>()=>this.world.snack(s,{x:this.spot(B_),z:0.25,by:e});if(t==="feast")return this.pet.feast(z_.map(n),i);return this.pet.eat(n(t)(),i)}spot(t){let{pet:e,world:i}=this;return pt(e.x+(e.x>0?-t:t),-i.reach,i.reach)}}var G_=[{name:"position",size:3,Type:Int16Array,most:32767},{name:"normal",size:3,Type:Int8Array,most:127},{name:"aSoft",size:3,Type:Int8Array,most:127},{name:"aMark",size:1,Type:Uint8Array,most:1},{name:"aLine",size:1,Type:Uint8Array,most:255},{name:"aShade",size:1,Type:Uint8Array,most:255},{name:"aHead",size:1,Type:Uint8Array,most:255},{name:"skinIndex",size:4,Type:Uint8Array,most:1},{name:"skinWeight",size:4,Type:Uint8Array,most:255}],H_=(t)=>t>65535?Uint32Array:Uint16Array;class Td{constructor(t){this.bytes=t,this.at=0}take(t,e){let i=this.at;return this.at+=e*t.BYTES_PER_ELEMENT,new t(this.bytes.slice(i,this.at))}text(t){return new TextDecoder().decode(this.take(Uint8Array,t))}}function V_(t){for(let e=0;e<t.length;e+=4){let i=t[e]+t[e+1]+t[e+2]+t[e+3]||1;for(let n=0;n<4;n++)t[e+n]/=i}return t}function W_({name:t,most:e},i,n){if(t==="skinIndex")return new Uint16Array(i);let s=t==="position"?n/e:1/e,r=Float32Array.from(i,(a)=>a*s);return t==="skinWeight"?V_(r):r}function X_(t,e){let i=new Float32Array(t.length*4);return t.forEach((n,s)=>i.set(e[n],s*4)),i}function q_(t,{lists:e,count:i,faces:n,big:s,tints:r,layers:a}){let o=new Qe;for(let l of G_){if(!e.includes(l.name))continue;let h=t.take(l.Type,i*l.size);o.setAttribute(l.name,new Ie(W_(l,h,s),l.size))}return o.setAttribute("aTint",new Ie(X_(o.attributes.aMark.array,r),4)),o.setIndex(new Ie(t.take(H_(i),n),1)),o.userData.layers=a,o}function Y_(t){let e=new Td(t),[i]=e.take(Uint32Array,1),n=JSON.parse(e.text(i));return new Map(n.map((s)=>[s.name,q_(e,s)]))}async function Ol(t){if(!t.ok)throw Error(`${t.url} answered ${t.status}`);let e=t.body.pipeThrough(new DecompressionStream("gzip"));return Y_(await new Response(e).arrayBuffer())}var Z_={L:{walk:0,run:0,pair:1},R:{walk:0.5,run:0.5,pair:0},FL:{walk:0.25,run:0,pair:0},FR:{walk:0.75,run:0.5,pair:1},BL:{walk:0,run:0.5,pair:1},BR:{walk:0.5,run:0,pair:0}},Ad=1.12,Hs=new w,Bl=new w,$_=new Ut,Rd=new Ut,Cd=new ae;class zl{constructor(t,e){let i=e.slice(4),n=t.clay.at(e);this.pet=t,this.name=e,this.beat=Z_[i],this.side=i.endsWith("L")?1:-1,this.front=i.startsWith("F"),this.bone=t.bone[e],this.shin=t.bone[`shin${i}`],this.shin.matrixAutoUpdate=!1,this.joint=t.clay.at(`shin${i}`),this.way=new w(...n).sub(new w(...this.joint)),this.long=this.way.length(),this.way.normalize(),this.rest=[n[0],n[2]],this.high=n[1],this.x=n[0],this.y=0,this.z=n[2],this.turn=0,this.pitch=0,this.step=null,this.ready=!0,this.last=null,this.to=null,this.tip=null,this.arm=null}home(t=0){let{pet:e,rest:i}=this,{x:n,z:s}=e.toWorld([i[0]*(1+0.12*e.now.crouch),0,i[1]]);return[n+e.vx*t,s+e.vz*t]}stand(){[this.x,this.z]=this.home(),this.y=0,this.pitch=0,this.turn=this.pet.heading,this.step=null}land(){if(!this.to)this.stand()}hold(t,e=null){this.to=t,this.tip=e}release(){if(!this.to)return;this.hold(null),this.arm=null,this.begin(0.22,0.02)}begin(t,e){let{x:i,y:n,z:s,turn:r,pitch:a}=this;this.step={t:0,time:t,high:e,x:i,y:n,z:s,turn:r,pitch:a}}tick(t,e){let{pet:i,bone:n}=this;if(this.to)this.ride(e);else if(i.air)this.dangle(i.air,e);else this.walk(t,e);n.position.set(this.x,i.floor+this.high+this.y,this.z),n.rotation.set(this.pitch,this.turn,0,"YXZ")}ride(t){let{pet:e,joint:i}=this,n=typeof this.to==="function",s=e.height-e.now.crouch*e.legs-this.high,r=e.toBody({x:this.x,y:this.y-s,z:this.z}),a=n?this.to():this.to;this.arm??=r.map((c)=>new Bs(n?7:3.4,0.12,c));let[o,l,h]=this.arm.map((c,p)=>c.step(a[p],t)),u=e.toWorld([o,l,h]),d=this.tip??-pt(xi(h-i[2],i[1]-l),-0.4,1.5);this.x=u.x,this.y=vt(0,l+s),this.z=u.z,this.turn+=ei(e.heading-this.turn)*(1-ke(-14*t)),this.pitch=Me(this.pitch,d,12,t),this.step=null}dangle({y:t,vy:e},i){let n=this.home(),[s,r]=this.last??n,a=ke(-16*i),o=e>0;this.x=n[0]+(this.x-s)*a,this.z=n[1]+(this.z-r)*a,this.y=Me(this.y,o?vt(0,t-0.05):t+0.03*pt(t*6),40,i),this.pitch=Me(this.pitch,o?0.5:-0.12,14,i),this.turn=this.pet.heading,this.last=n,this.step=null,this.ready=!1}walk(t,e){let i=Os(t.phase+(t.running?this.beat.run:this.beat.walk));if(this.last=null,i<t.duty)this.ready=!0;if(!this.step)this.lift(i,t);if(this.step)this.swing(t,e)}lift(t,e){let[i,n]=this.home(),s=Ht(i-this.x,n-this.z),r=e.moving?this.stride(s,t,e):this.shuffle(s);if(!r)return;this.begin(...r),this.ready=!1}stride(t,e,{duty:i,long:n,rate:s,lift:r}){if(!(e>=i&&this.ready)&&t<=n*0.62)return null;return[pt((1-i)/vt(s,0.4),0.1,0.32),r]}shuffle(t){return this.crooked(t)?[0.17,0.055+St(0.05,t*0.3)]:null}crooked(t){let e=Jt(ei(this.pet.heading-this.turn));if(t+e*0.16<=0.05)return!1;return!this.pet.feet.some(({step:i,beat:n})=>i&&n.pair!==this.beat.pair)}swing({moving:t,duty:e,long:i},n){let{step:s,pet:r}=this;s.t=St(1,s.t+n/s.time);let a=t?e*i/2/vt(r.pace,0.3):0,[o,l]=this.home((1-s.t)*s.time+a),h=ni(0,1,s.t);if(this.x=ti(s.x,o,h),this.z=ti(s.z,l,h),this.y=ti(s.y,0,h)+s.high*tt(gi*s.t**0.85),this.turn=s.turn+ei(r.heading-s.turn)*h,this.pitch=s.pitch*(1-h)+tt(Kt*s.t)*0.35*St(1,s.high*7),s.t<1)return;this.step=null,this.y=0,this.pitch=0}flip(t,e){this.bone.position.sub(t).applyQuaternion(e).add(t),this.bone.quaternion.premultiply(e)}settle({air:t,touch:e,feelers:i}){if(t&&!this.to)this.reel();if(t||this.to)e.shift(this.bone,i[this.name]);this.follow()}reel(){let{bone:t,shin:e,long:i}=this;Bl.copy(e.rest).applyMatrix4(e.parent.matrixWorld).sub(t.position);let n=Bl.length();if(n<=Ad*i)return;t.position.addScaledVector(Bl,1-Ad*i/n),t.updateMatrixWorld(!0)}follow(){let{bone:t,shin:e,way:i,long:n}=this;Hs.setFromMatrixPosition(t.matrixWorld).applyMatrix4($_.copy(e.parent.matrixWorld).invert()).sub(e.rest);let s=0.5*n-Hs.length();if(s>0)Hs.addScaledVector(i,s);let r=St(2.4,Hs.length()/n),a=pt(1/_e(r),0.82,1.2),{x:o,y:l,z:h}=i,u=r-a;Rd.set(a+u*o*o,u*o*l,u*o*h,0,u*o*l,a+u*l*l,u*l*h,0,u*o*h,u*l*h,a+u*h*h,0,0,0,0,1),Cd.setFromUnitVectors(i,Hs.normalize()),e.matrix.makeRotationFromQuaternion(Cd).multiply(Rd).setPosition(e.rest),e.updateMatrixWorld(!0)}}var na=26,Pd=10;var kl=`
const vec3 KEY = vec3(-0.46, 0.68, 0.57);
#ifdef USE_SKINNING
attribute float aHead;
uniform vec4 uJaw, uCheek, uLump;
uniform vec2 uFull;
uniform vec3 uLumpTo;

uniform vec3 uMouthAt, uMouthU, uMouthV, uMouthN;
uniform vec4 uMouth;
uniform float uMouthDeep, uMouthWrap;
vec3 lips(vec3 p) {
  vec3 d = p - uMouthAt;
  float back = dot(d, uMouthN) + uMouthWrap;
  return vec3(atan(dot(d, uMouthU), max(back, 0.001)) * uMouthWrap / uMouth.x, dot(d, uMouthV), back);
}
float lipLine(float x) {
  float bow = max(0.0, 1.0 - x * x), w = uMouth.x;
  float smile = -uMouth.y * w * 0.55 * bow + uMouth.y * w * 0.2;
  float cat = -abs(sin(clamp(x, -1.0, 1.0) * 3.14159)) * w * 0.3 * (0.5 + uMouth.y);
  return mix(smile, cat, uMouth.w);
}
#endif
attribute vec4 aTint;
attribute vec3 aSoft;
attribute float aMark, aShade, aLine;
uniform float uLine;
varying vec3 vRest, vN, vAt;
varying vec4 vTint;
varying float vMark, vShade, vHead;
#include <skinning_pars_vertex>
void main() {
  vRest = position; vTint = aTint; vMark = aMark; vShade = aShade; vHead = 0.0;
  vec3 objectNormal = normal, soft = aSoft, transformed = position;
  #ifdef USE_SKINNING
  vHead = aHead;
  if (uJaw.w > 0.001 && aHead > 0.01) {
    vec3 l = lips(position);
    float bow = max(0.0, 1.0 - l.x * l.x), drop = uMouth.z * uMouthDeep * sqrt(bow);
    float turn = uJaw.w * aHead * smoothstep(0.0, drop + 0.03, lipLine(l.x) - l.y) * pow(max(0.0, 1.0 - 0.36 * l.x * l.x), 1.2) * smoothstep(uJaw.y, uJaw.y + 0.22, position.z);
    vec2 arm = position.yz - uJaw.xy;
    float cs = cos(turn), sn = sin(turn);
    transformed.yz = uJaw.xy + vec2(arm.x * cs - arm.y * sn, arm.x * sn + arm.y * cs);
  }
  vec3 ball = vec3(abs(position.x), position.yz) - uCheek.xyz + vec3(0.02, 0.05, 0.02);
  float cheek = exp(-dot(ball, ball) / (uCheek.w * uCheek.w * 3.2)) * (position.x > 0.0 ? uFull.x : uFull.y) * aHead;
  vec3 far = position - uLump.xyz;
  float along = dot(far, uLumpTo) / 0.14;
  transformed += normal * (cheek * uCheek.w * 1.15 + uLump.w * exp(-along * along - dot(far, far) / 0.36));
  #include <skinbase_vertex>
  #include <skinnormal_vertex>
  soft = (skinMatrix * vec4(soft, 0.0)).xyz;
  #include <skinning_vertex>
  #endif
  float full = min(1.0, length(objectNormal) * 1.4);
  vec3 out_ = normalize(mat3(modelMatrix) * objectNormal);
  vec4 at = modelMatrix * vec4(transformed, 1.0);
  at.xyz += out_ * uLine * full * mix(1.25, 0.62, smoothstep(-0.7, 0.8, dot(out_, KEY))) * length(modelMatrix[1].xyz) * aLine;
  vN = mat3(modelMatrix) * soft; vAt = at.xyz;
  vec4 seen = viewMatrix * at;
  gl_Position = projectionMatrix * seen;
  if (uLine > 0.0) {
    vec4 back = projectionMatrix * vec4(seen.xy, seen.z - uLine * (aMark < 0.5 ? 1.6 : 0.3), 1.0);
    gl_Position.z = back.z / back.w * gl_Position.w;
  }
}`;var Id=`

precision highp float;
varying vec3 vRest, vN, vAt;
varying vec4 vTint;
varying float vMark, vShade, vHead;
uniform float uLine;
uniform vec3 uTop, uInk;
uniform vec4 uCoat[10];
uniform float uToast;

const vec3 KEY = vec3(-0.46, 0.68, 0.57);
float hash(vec3 p) { p = fract(p * 0.3183099 + 0.1); p *= 17.0; return fract(p.x * p.y * p.z * (p.x + p.y + p.z)); }
float cloud(vec3 p) {
  vec3 i = floor(p), f = fract(p);
  f = f * f * (3.0 - 2.0 * f);
  vec4 low = vec4(hash(i), hash(i + vec3(1, 0, 0)), hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)));
  vec4 high = vec4(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)));
  vec4 side = mix(low, high, f.z);
  vec2 row = mix(side.xz, side.yw, f.x);
  return mix(row.x, row.y, f.y);
}
float crisp(float v) { float w = fwidth(v) * 0.75 + 1e-4; return smoothstep(-w, w, v); }
vec3 dusk(vec3 c) { return max(mix(vec3(dot(c, vec3(0.3, 0.59, 0.11))), c, 1.14), 0.0) * vec3(0.69, 0.56, 0.74); }
vec3 ink(vec3 c) { return mix(dusk(c) * 0.085, vec3(0.022, 0.008, 0.014), 0.35); }
vec3 lit(vec3 c, vec3 N, float shade, float sun, float shine, float hand) {
  float day = crisp(dot(N, KEY) + (min(shade, 0.75) - 0.75) * 0.4 + 0.1 + hand) * sun;
  vec3 out_ = mix(dusk(c), c, day);
  if (shine < 0.5) return out_;
  return mix(out_, vec3(1.0, 0.98, 0.95), crisp(dot(N, normalize(KEY + vec3(0.0, 0.1, 1.0))) - 0.965) * 0.85);
}
vec3 screen(vec3 c) {
  c = clamp(c, 0.0, 1.0);
  return mix(c * 12.92, 1.055 * pow(c, vec3(0.41666)) - 0.055, step(0.0031308, c));
}

uniform int uCount;
uniform vec4 uPatch[130];
vec3 turn(vec3 v, vec4 q) { return v + 2.0 * cross(q.xyz, cross(q.xyz, v) + q.w * v); }
float spots(vec3 p, float seed) {
  vec3 i = floor(p), f = fract(p);
  float best = 9.0;
  for (int x = -1; x <= 1; x++) for (int y = -1; y <= 1; y++) for (int z = -1; z <= 1; z++) {
    vec3 g = vec3(x, y, z), o = vec3(hash(i + g + seed), hash(i + g + seed + 11.0), hash(i + g + seed + 23.0));
    float r = 0.7 + 0.6 * hash(i + g + seed + 37.0);
    best = min(best, length(g + 0.2 + 0.6 * o - f) / r);
  }
  return best;
}
float cover(float d) { float w = fwidth(d) * 0.75 + 1e-5; return 1.0 - smoothstep(-w, w, d); }
float tufts(vec2 at, float fur) {
  if (fur < 1.0) return 0.0;
  float t = atan(at.y, at.x) / 6.28318 * floor(fur), k = floor(t), lean = fract(t);
  float low = smoothstep(0.35, -0.45, at.y / (length(at) + 1e-4));
  return (abs(lean - 0.36) * (lean < 0.36 ? 2.78 : 1.56) - 0.5) * fract(fur) * (0.55 + 0.7 * hash(vec3(k, floor(fur), 3.0))) * low;
}
vec3 paint(vec3 p, vec3 c, float hand) {
  for (int i = 0; i < uCount; i++) {
    vec4 a = uPatch[i * 5], b = uPatch[i * 5 + 1], q = uPatch[i * 5 + 2], col = uPatch[i * 5 + 3], e = uPatch[i * 5 + 4];
    if (abs(e.w - vMark) > 0.5) continue;
    vec3 s = b.w > 0.5 ? vec3(abs(p.x), p.yz) : p;
    s = turn(s - a.xyz, q);
    float k = length(s * b.xyz), g = length(s * b.xyz * b.xyz), small = min(1.0, 3.0 / max(b.x, max(b.y, b.z)));
    float d = k * (k - 1.0) / max(g, 1e-4) + hand * small * small + tufts(s.xy * b.xy, a.w), m = cover(d);
    if (e.x > 0.0) m *= cover((spots(p * e.x, e.z) - e.y) / e.x);
    c = mix(c, col.rgb, m);
  }
  return c;
}

uniform vec3 uEyeAt[2], uEyeU[2], uEyeV[2], uEyeN[2], uIris;
uniform vec4 uLid[2];
uniform vec2 uGaze[2], uEyeSize;
uniform float uPupil, uDizzy;
const vec3 WHITE = vec3(1.0);
void eye(int i, vec3 p, inout vec3 c, inout float flat_) {
  vec3 d = p - uEyeAt[i];
  if (dot(d, uEyeN[i]) < -0.16 || dot(d, d) > 0.4) return;
  vec2 g = uGaze[i], e = vec2(dot(d, uEyeU[i]), dot(d, uEyeV[i])) / (uEyeSize * (1.0 + 0.5 * max(0.0, uPupil - 1.0))) - g * 0.42;
  float far = length(e);
  if (far > 1.7) return;
  float px = fwidth(e.y) + 1e-4;
  vec4 lid = uLid[i];
  float bow = 1.0 - e.x * e.x, arc = lid.z * (0.62 * bow - 0.3) - (1.0 - abs(lid.z)) * 0.12 * bow;
  float rimY = sqrt(max(bow, 0.0));
  float top = mix(rimY + 0.06, arc, lid.x) + lid.w * e.x * (1.0 - lid.x) - max(lid.w, 0.0) * 0.12;
  float low = mix(-rimY - 0.06, arc, max(lid.x, lid.y));
  float open = 1.0 - smoothstep(1.0 - px, 1.0 + px, far);
  open *= smoothstep(top + px, top - px, e.y) * smoothstep(low - px, low + px, e.y);
  float wide = uPupil * 1.12;
  vec2 r = (e - g * max(0.0, 1.0 - wide) * 1.4) / wide;
  float ring = length(r), rp = fwidth(ring) + 1e-4, bead = 1.0 - smoothstep(1.0 - rp, 1.0 + rp, ring);
  vec3 dark = mix(uIris * 0.07, vec3(0.014, 0.007, 0.014), 0.55);
  vec3 iris = mix(dark, uIris, crisp(length(r - vec2(0.0, 0.3)) - 0.78) * (1.0 - crisp(ring - 0.76)));
  vec2 h = (r - vec2(-0.27, 0.36)) / vec2(0.32, 0.27), h2 = (r - vec2(0.27, -0.24)) / vec2(0.13, 0.11);
  iris = mix(iris, WHITE, (1.0 - crisp(min(length(h), length(h2)) - 1.0)) * step(0.62, uPupil));
  vec3 ball = mix(WHITE, iris, bead);
  if (uDizzy > 0.0) ball = mix(WHITE, dark, crisp(0.24 - abs(fract(far * 1.7 - atan(e.y, i == 0 ? e.x : -e.x) / 6.28318 - uDizzy) - 0.5)));
  float bare = step(wide, 0.97) + step(1e-4, uDizzy);
  ball = mix(ball, uInk, smoothstep(0.88 - px, 0.88 + px, far) * min(bare, 1.0));
  c = mix(c, ball, open);
  flat_ = max(flat_, open);
  float shut = smoothstep(0.45, 0.95, max(lid.x, 0.0));
  float line = abs(e.y - arc) - 0.15 * (0.42 + 0.58 * sqrt(max(bow, 0.0))) * shut;
  float tip = 1.0 - smoothstep(0.96, 1.04, abs(e.x));
  float lash = (1.0 - smoothstep(-px, px, line)) * tip * step(0.01, shut);
  c = mix(c, uInk, lash);
  float edge = (1.0 - smoothstep(0.1 - px, 0.1 + px, abs(e.y - top))) * (1.0 - smoothstep(1.0, 1.0 + px * 2.0, far));
  edge *= smoothstep(0.02, 0.12, lid.x + abs(lid.w)) * (1.0 - shut);
  c = mix(c, uInk, edge);
  flat_ = max(flat_, max(lash, edge));
}


uniform vec3 uMouthAt, uMouthU, uMouthV, uMouthN;
uniform vec4 uMouth;
uniform float uMouthDeep, uMouthWrap;
vec3 lips(vec3 p) {
  vec3 d = p - uMouthAt;
  float back = dot(d, uMouthN) + uMouthWrap;
  return vec3(atan(dot(d, uMouthU), max(back, 0.001)) * uMouthWrap / uMouth.x, dot(d, uMouthV), back);
}
float lipLine(float x) {
  float bow = max(0.0, 1.0 - x * x), w = uMouth.x;
  float smile = -uMouth.y * w * 0.55 * bow + uMouth.y * w * 0.2;
  float cat = -abs(sin(clamp(x, -1.0, 1.0) * 3.14159)) * w * 0.3 * (0.5 + uMouth.y);
  return mix(smile, cat, uMouth.w);
}
uniform vec3 uMouthMore;
uniform float uYum;
void tongue(vec2 t, float wide, float thick, inout vec3 c, inout float flat_) {
  float tip = wide * 1.5 * uYum;
  float lick = length(vec2(t.x / wide, min(0.0, t.y) / max(tip, 0.001))), rim = thick * 0.8 / wide, lp = fwidth(lick) + 1e-4;
  float out_ = (1.0 - smoothstep(1.0 + rim - lp, 1.0 + rim + lp, lick)) * step(t.y, 0.0);
  float fold = (1.0 - smoothstep(rim * 0.45, rim * 0.45 + lp, abs(t.x) / wide)) * step(-tip * 0.62, t.y) * 0.45;
  c = mix(c, mix(vec3(0.93, 0.28, 0.33), uInk, max(smoothstep(1.0 - lp, 1.0 + lp, lick), fold)), out_);
  flat_ = max(flat_, out_);
}
void mouth(vec3 p, inout vec3 c, inout float flat_) {
  if (uMouth.x <= 0.0) return;
  vec3 l = lips(p);
  if (l.z < 0.02 || abs(l.x) > 1.35) return;
  float w = uMouth.x, x = l.x, ax = abs(x), bow = max(0.0, 1.0 - x * x), top = lipLine(x);
  vec2 q = vec2(x * w, l.y);
  if (abs(q.y) > w * 2.2 + 0.2) return;
  float drop = uMouth.z * uMouthDeep;
  float bowl = top - drop * sqrt(bow);
  top += uMouthMore.x * uMouth.z * min(w * 0.55, 0.05) * sqrt(bow);
  float px = fwidth(q.y) + 1e-5, px2 = fwidth(x) + 1e-5;
  float inside = smoothstep(top + px, top - px, q.y) * smoothstep(bowl - px, bowl + px, q.y) * (1.0 - smoothstep(1.0 - px2, 1.0 + px2, ax)) * step(0.004, drop);
  vec3 hole = vec3(0.17, 0.022, 0.05);
  float back = length(vec2(x * 1.25, (q.y - bowl) / max(drop, 0.001) * 1.5 - 0.08));
  hole = mix(hole, vec3(0.86, 0.2, 0.25), 1.0 - smoothstep(0.62, 0.62 + px / max(drop, 0.001) * 1.6, back));
  float saw = uMouthMore.y * sqrt(max(0.0, 1.0 - 1.7 * abs(fract(x * uMouthMore.z + 0.5) - 0.5))) * smoothstep(0.0, 0.25, bow);
  hole = mix(hole, vec3(1.0, 0.98, 0.93), smoothstep(top - saw - px, top - saw + px, q.y) * step(0.001, uMouthMore.y) * smoothstep(0.0, 0.3, uMouth.z));
  c = mix(c, hole, inside);
  float thick = max(0.012, w * 0.06) * (0.4 + 0.6 * sqrt(bow));
  float line = 1.0 - smoothstep(thick - px, thick + px, abs(q.y - top));
  float under = (1.0 - smoothstep(thick * 0.7 - px, thick * 0.7 + px, abs(q.y - bowl))) * step(0.004, drop);
  float drawn = max(line, under) * (1.0 - smoothstep(1.0 - px2, 1.0 + px2, ax));
  if (uYum > 0.02) tongue(vec2((x - 0.45) * w, q.y - lipLine(0.45)), clamp(w * 0.3, 0.035, 0.075), thick, c, flat_);
  c = mix(c, uInk, drawn);
  flat_ = max(flat_, max(inside, drawn));
}

uniform vec4 uCheek;
uniform vec3 uCheekColor;
uniform vec2 uFull;
uniform float uBlush;
void cheeks(vec3 p, inout vec3 c) {
  vec3 s = (vec3(abs(p.x), p.yz) - uCheek.xyz) / (uCheek.w * vec3(1.0, 0.68, 1.0));
  c = mix(c, uCheekColor, crisp(uBlush - length(s)) * 0.62 * step(0.05, uBlush));
  float much = p.x > 0.0 ? uFull.x : uFull.y;
  if (much < 0.25 || p.z < 0.0) return;
  vec2 d = vec2(abs(p.x), p.y) - uCheek.xy + vec2(0.02, 0.05);
  float along = (atan(d.y, -d.x) + 0.45) / 0.85, thin = 0.016 * min(much, 1.0) * sqrt(max(0.0, 1.0 - along * along));
  c = mix(c, uInk, cover(abs(length(d) - uCheek.w * 1.35) - thin) * step(0.001, thin));
}

uniform mat4 uSkull;
float sun(vec3 at) {
  if (uSkull[3][3] < 0.5) return 1.0;
  vec3 o = (uSkull * vec4(at, 1.0)).xyz, d = mat3(uSkull) * KEY;
  float b = dot(o, d), a = dot(d, d), k = b * b / a - dot(o, o) + 0.95, hit = crisp(k);
  return vHead > 0.85 || b > 0.0 && (dot(o, o) > 1.0 || vHead > 0.5) ? 1.0 : 1.0 - hit;
}
void main() {
  vec3 c = vTint.rgb;
  float flat_ = 0.0, hand = cloud(vRest * 5.0) - 0.5;
  if (vMark < 0.5) c = uTop;
  else if (uCoat[int(vMark + 0.5)].a > 0.5) c = uCoat[int(vMark + 0.5)].rgb;
  c = paint(vRest, c, hand * 0.022);
  if (uToast > 0.0) c *= mix(vec3(1.0), vec3(0.42, 0.27, 0.2), uToast * mix(0.55, 1.0, crisp(cloud(vRest * 9.0) - 0.5)));
  if (uLine > 0.0) { gl_FragColor = vec4(screen(ink(c)), 1.0); return; }
  if (vMark < 0.5 && uEyeSize.x > 0.0) {
    cheeks(vRest, c);
    eye(0, vRest, c, flat_);
    eye(1, vRest, c, flat_);
    mouth(vRest, c, flat_);
  }
  gl_FragColor = vec4(screen(mix(lit(c, normalize(vN), vShade, sun(vAt), vTint.a, hand * 0.09), c, flat_)), 1.0);
}`,Ld=`

precision highp float;
varying vec3 vRest, vN, vAt;
varying vec4 vTint;
varying float vMark, vShade, vHead;
uniform float uLine;

const vec3 KEY = vec3(-0.46, 0.68, 0.57);
float hash(vec3 p) { p = fract(p * 0.3183099 + 0.1); p *= 17.0; return fract(p.x * p.y * p.z * (p.x + p.y + p.z)); }
float cloud(vec3 p) {
  vec3 i = floor(p), f = fract(p);
  f = f * f * (3.0 - 2.0 * f);
  vec4 low = vec4(hash(i), hash(i + vec3(1, 0, 0)), hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)));
  vec4 high = vec4(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)));
  vec4 side = mix(low, high, f.z);
  vec2 row = mix(side.xz, side.yw, f.x);
  return mix(row.x, row.y, f.y);
}
float crisp(float v) { float w = fwidth(v) * 0.75 + 1e-4; return smoothstep(-w, w, v); }
vec3 dusk(vec3 c) { return max(mix(vec3(dot(c, vec3(0.3, 0.59, 0.11))), c, 1.14), 0.0) * vec3(0.69, 0.56, 0.74); }
vec3 ink(vec3 c) { return mix(dusk(c) * 0.085, vec3(0.022, 0.008, 0.014), 0.35); }
vec3 lit(vec3 c, vec3 N, float shade, float sun, float shine, float hand) {
  float day = crisp(dot(N, KEY) + (min(shade, 0.75) - 0.75) * 0.4 + 0.1 + hand) * sun;
  vec3 out_ = mix(dusk(c), c, day);
  if (shine < 0.5) return out_;
  return mix(out_, vec3(1.0, 0.98, 0.95), crisp(dot(N, normalize(KEY + vec3(0.0, 0.1, 1.0))) - 0.965) * 0.85);
}
vec3 screen(vec3 c) {
  c = clamp(c, 0.0, 1.0);
  return mix(c * 12.92, 1.055 * pow(c, vec3(0.41666)) - 0.055, step(0.0031308, c));
}
void main() {
  vec3 c = uLine > 0.0 ? ink(vTint.rgb) : lit(vTint.rgb, normalize(vN), vShade, 1.0, vTint.a, 0.0);
  gl_FragColor = vec4(screen(c), 1.0);
}`;var J_="#2b1a22",K_=0.02,j_=new Xe,Gl=new ae,sa=new Gt,un=(t,e)=>Array.from({length:t},e),ra=()=>new w,ls=()=>new ee(0,0,0,0);function Q_(){let t={uLine:0,uCount:0,uPatch:un(na*5,ls),uTop:new Gt,uCoat:un(Pd,ls),uToast:0,uEyeAt:un(2,ra),uEyeU:un(2,ra),uEyeV:un(2,ra),uEyeN:un(2,ra),uEyeSize:new Ft,uIris:new Gt,uLid:un(2,ls),uGaze:un(2,()=>new Ft),uPupil:1,uDizzy:0,uInk:new Gt(J_),uMouthAt:new w,uMouthU:new w(1,0,0),uMouthV:new w(0,1,0),uMouthN:new w(0,0,1),uMouth:ls(),uMouthMore:new w,uMouthDeep:0.1,uMouthWrap:0.5,uJaw:ls(),uYum:0,uCheek:new ee(9,9,9,0.1),uCheekColor:new Gt,uBlush:0,uFull:new Ft,uLump:ls(),uLumpTo:new w,uSkull:new Ut().multiplyScalar(0)};return Object.fromEntries(Object.entries(t).map(([e,i])=>[e,{value:i}]))}var aa=()=>new Oe({vertexShader:kl,fragmentShader:Id,uniforms:Q_()}),Nd=()=>new Oe({vertexShader:kl,fragmentShader:Ld,uniforms:{uLine:{value:0}}});function hs({vertexShader:t,fragmentShader:e,uniforms:i},n=K_){let s=new Oe({vertexShader:t,fragmentShader:e,side:qe});return s.uniforms={...i,uLine:{value:n}},s}function ty(t,{at:e,r:i,fur:n,turn:s,both:r,spots:a,color:o},l){let[h,u,d,c,p]=t;if(Gl.identity(),s)Gl.setFromEuler(j_.set(...s)).invert();sa.set(o),h.set(...e,n?n[0]+n[1]:0),u.set(...i.map((y)=>1/y),Number(r)),d.set(...Gl.toArray()),c.set(sa.r,sa.g,sa.b,1),p.set(a?.scale??0,a?.size??0,a?.seed??0,l)}function cs({uniforms:t},{layers:e,paints:i},n){if(i.length>na)throw Error(`${i.length} paint marks, the skin holds ${na}`);t.uTop.value.set(e[0].color),t.uCount.value=i.length,i.forEach((s,r)=>ty(t.uPatch.value.slice(r*5,r*5+5),s,n.indexOf(s.on)))}function Dd({uniforms:t},{eyes:e,cheeks:i},n){if(n.eyes.forEach(({at:s,u:r,v:a,n:o},l)=>{t.uEyeAt.value[l].fromArray(s),t.uEyeU.value[l].copy(r),t.uEyeV.value[l].copy(a),t.uEyeN.value[l].copy(o)}),t.uEyeSize.value.set(...e.size),t.uIris.value.set(e.iris),t.uCheek.value.set(...n.cheek,i.size),t.uCheekColor.value.set(i.color??"#ff8a8a"),n.lips)ey(t,n.lips)}function ey(t,{at:e,u:i,v:n,n:s,wrap:r,hinge:a}){t.uMouthAt.value.fromArray(e),t.uMouthU.value.copy(i),t.uMouthV.value.copy(n),t.uMouthN.value.copy(s),t.uMouthWrap.value=r,t.uJaw.value.set(...a,0,0)}var iy=0.05,ny=new Gt;function Hl(t){let{r:e,g:i,b:n}=ny.set(t),s=Math.cbrt(0.4122214708*e+0.5363325363*i+0.0514459929*n),r=Math.cbrt(0.2119034982*e+0.6806995451*i+0.1073969566*n),a=Math.cbrt(0.0883024619*e+0.2817188376*i+0.6299787005*n),o=1.9779984951*s-2.428592205*r+0.4505937099*a,l=0.0259040371*s+0.7827717662*r-0.808675766*a;return{light:0.2104542553*s+0.793617785*r-0.0040720468*a,rich:Ht(o,l),hue:xi(l,o)}}function sy({light:t,rich:e,hue:i}){let n=e*zt(i),s=e*tt(i),r=(t+0.3963377774*n+0.2158037573*s)**3,a=(t-0.1055613458*n-0.0638541728*s)**3,o=(t-0.0894841775*n-1.291485548*s)**3;return[pt(4.0767416621*r-3.3077115913*a+0.2309699292*o),pt(-1.2684380046*r+2.6097574011*a-0.3413193965*o),pt(-0.0041960863*r-0.7034186147*a+1.707614701*o)]}var Ud={pale:{follows:({rich:t},e)=>t>=0.012&&t<=0.075&&e<=0.6,light:0.3,rich:(t,e,i)=>0.6*i.rich*(t.rich/e.rich)},vivid:{follows:({rich:t},e)=>t>=0.045&&e<=0.45,light:0.6,rich:(t,e,i)=>t.rich*ti(1,i.rich/e.rich,0.8)}};function ry(t,e){let i=Hl(t),n=Hl(e),s=i.rich<iy?Ud.pale:Ud.vivid;return(r)=>{let a=Hl(r),o=ei(a.hue-i.hue);if(!s.follows(a,Jt(o)))return null;return sy({light:pt(a.light+(n.light-i.light)*s.light),rich:s.rich(a,i,n),hue:n.hue+pt(o,-0.4,0.4)*0.45})}}function Fd(t,e,i,n){cs(t,e,i);let{uTop:s,uPatch:r,uCoat:a}=t.uniforms;if(a.value.forEach((h)=>h.set(0,0,0,0)),!n)return;let o=ry(e.layers[0].color,n),l=o(e.layers[0].color);if(l)s.value.setRGB(...l);e.paints.forEach(({color:h},u)=>{let d=o(h);if(d)r.value[u*5+3].set(...d,1)}),e.layers.slice(1).forEach(({name:h,keep:u,color:d})=>{let c=u?null:o(d);if(c)a.value[i.indexOf(h)].set(...c,1)})}class Od{next=ii(0.5,3);age=1;step(t){if(this.next-=t,this.age+=t,this.next<0)this.age=0,this.next=oe()<0.18?0.28:ii(1.8,5);return this.age<0.07?ni(0,0.07,this.age):1-ni(0.09,0.2,this.age)}}class Bd{next=ii(1,4);age=1;side=1;step(t){if(this.next-=t,this.age+=t/0.35,this.next>=0)return;this.next=ii(2,6),this.age=0,this.side=oe()<0.5?1:-1}of(t){if(this.age>=1||t!==this.side)return 0;return tt(this.age*Kt*1.5)*0.3*(1-this.age)*t}}class zd{constructor(t,e,i){this.way=t,this.time=e,this.size=i,this.t=0}step(t,{uLump:e,uLumpTo:i}){this.t+=t/this.time;let n=pt(this.t)*(this.way.length-1),s=St(this.way.length-2,hn(n)),[r,a]=[this.way[s],this.way[s+1]],o=this.size*ni(0,0.18,this.t)*(1-ni(0.8,1.25,this.t));return e.value.set(...r.map((l,h)=>ti(l,a[h],n-s)),o),i.value.set(...r.map((l,h)=>a[h]-l)).normalize(),this.t<=1.25}}class Vl{constructor(t){this.pet=t,this.uniforms=t.mesh.material.uniforms,this.blink=new Od,this.twitch=new Bd,this.lump=null}gulp(t,e){this.lump=new zd(this.pet.throat,t,e)}step(t){if(this.eyes(this.blink.step(t)),this.pet.face.mouth)this.mouth();if(this.cheeks(),this.shadow(),this.twitch.step(t),this.lump&&!this.lump.step(t,this.uniforms))this.lump=null,this.uniforms.uLump.value.w=0}eyes(t){let{now:e,gaze:i,time:n}=this.pet,{uLid:s,uGaze:r,uPupil:a,uDizzy:o}=this.uniforms,l=pt(vt(e.lid,t*(1-pt(e.pupil-1.2))));[1,-1].forEach((h,u)=>{s.value[u].set(l,pt(e.squint),pt(e.bend,-1,1),e.angry*h),r.value[u].set(i.x-1.1*e.cross*h,i.y)}),a.value=pt(e.pupil,0.25,1.24),o.value=e.dizzy>0.4?1+n*1.6%1:0}mouth(){let{now:t,face:e,seats:i}=this.pet,{uMouth:n,uMouthMore:s,uMouthDeep:r,uJaw:a,uYum:o}=this.uniforms,{width:l,jaw:h,cat:u=0,teeth:d=0,toothed:c=3}=e.mouth,p=pt(t.open,0,1.4),y=l*(1+0.12*t.smile-0.32*t.round)*(1+0.18*t.gape);n.value.set(y,t.smile,p,u*(1-pt(t.open*1.6))),s.value.set(t.round,d,c),r.value=i.lips.deep*(1+0.9*t.gape),a.value.w=p*h*(1+0.35*t.gape),o.value=pt(t.yum,0,1.2)}cheeks(){let{now:t}=this.pet;this.uniforms.uBlush.value=pt(t.blush),this.uniforms.uFull.value.set(vt(0,t.cheekL),vt(0,t.cheekR))}shadow(){let{bone:t,skull:e}=this.pet;if(t.chest)this.uniforms.uSkull.value.multiplyMatrices(t.head.matrixWorld,e.box).invert()}}var ay={yaw:0,pitch:0},oa=new w;class Wl{constructor(t){this.pet=t,this.x=0,this.y=0,this.dx=0,this.dy=0,this.next=1,this.yaw=0,this.pitch=0,this.twist=0}towards({x:t,y:e,z:i}){this.pet.headAt(oa);let n=t-oa.x,s=i-oa.z;return{yaw:pt(ei(xi(n,s)-this.pet.heading),-1.5,1.5),pitch:pt(-xi(e-oa.y,vt(0.6,_e(n*n+s*s))),-0.6,0.6)}}wander(t,e){if(this.next-=t,this.next>=0)return;this.next=ii(0.5,2.4),this.dx=ye(e?0.04:0.18),this.dy=ye(e?0.025:0.07)}step(t){let{now:e,twirl:i,watch:n,world:s}=this.pet,r=n?n():s.interest(),{yaw:a,pitch:o}=r&&!i?this.towards(r):ay;this.wander(t,!!r);let l=a-this.yaw-this.twist-e.headYaw-e.twist,h=o-this.pitch-e.headPitch;this.x=Me(this.x,pt(l*0.55,-0.27,0.27)+this.dx,26,t),this.y=Me(this.y,pt(-h*0.5,-0.2,0.2)+this.dy,26,t),this.yaw=Me(this.yaw,pt(a*0.72,-0.95,0.95)*e.heed,7,t),this.pitch=Me(this.pitch,o*0.62*e.heed,7,t),this.twist=Me(this.twist,pt(a*0.2,-0.25,0.25)*e.heed,4.5,t)}}var oy={crouch:[3.4,0.25],stretch:[4.2,0.6],lean:[3,0.3],tilt:[2.8,0.35],twist:[2.8,0.25],lift:[3.6,0.3],side:[2.6,0.2],ahead:[3,0.25],headYaw:[2.8,0.2],headPitch:[3.2,0.3],headRoll:[2.8,0.32],headOut:[3.6,0.25],armL:[4.2,0.35],armR:[4.2,0.35],armFront:[3.4,0.3],ears:[4.4,0.4],tail:[2.8,0.35],wag:[2.4,0],puff:[4.4,0.5],cheekL:[6,0.45],cheekR:[6,0.45],yum:[6,0.35],open:[8,0.12],gape:[4,0.35],smile:[5,0.1],round:[6,0.1],lid:[9,0],squint:[7,0],bend:[10,0],angry:[6,0.1],pupil:[6,0.35],cross:[4,0.3],dizzy:[4,0],blush:[1.6,0],heed:[3,0]},ly={wag:0.25,pupil:1,heed:1},hy=({until:t,wait:e})=>t?t():e<=0;class Xl{static parts={};static mood={};static tempo=1;constructor({mouth:t,cheeks:e}){let{parts:i,mood:n,tempo:s}=this.constructor,r=Object.entries({...oy,...i});this.calm={...Object.fromEntries(r.map(([a])=>[a,0])),...ly,smile:t?.smile??0.5,blush:e.blush??0.35,...n},this.want={...this.calm},this.now={...this.calm},this.springs=Object.fromEntries(r.map(([a,[o,l]])=>[a,new Bs(o*s,l,this.calm[a])])),this.script=null,this.watch=null,this.free=()=>{}}run(t){this.script={story:t,wait:0,until:null},this.settleDown()}settleDown(){this.want={...this.calm},this.watch=null}think(t){let{script:e}=this;if(!e)return;e.wait-=t;for(let i=0;i<40&&this.script===e&&hy(e);i++)this.advance(e)}advance(t){t.until=null;let{value:e,done:i}=t.story.next();if(i)this.finish(t);else if(typeof e==="function")t.until=e;else t.wait=vt(0,t.wait)+e}finish(t){if(this.script!==t)return;this.script=null,this.settleDown(),this.free()}follow(t){for(let[e,i]of Object.entries(this.springs))this.now[e]=i.step(this.want[e],t)}set(t){return Object.assign(this.want,t),this}hold(t,e){return this.set(e),t}relax(...t){for(let e of t.length?t:Object.keys(this.calm))this.want[e]=this.calm[e];return this}kick(t,e){return this.springs[t].kick(e),this}}var kd=1.32,cy=3.1;class ql extends Xl{static girth=0.45;constructor(t,e){super(e);this.world=t,this.time=oe()*50,this.x=0,this.z=0,this.heading=0,this.vx=0,this.vz=0,this.floor=0,this.spin=0,this.stand=0,this.pace=0,this.motion={bob:0,roll:0,pitch:0,twist:0,side:0,stretch:0},this.goal=null,this.air=null,this.twirl=null,this.flip=null}get height(){return this.air?.y??0}get rise(){return this.air?.vy??0}run(t){this.goal=null,super.run(t)}place(t,e=0,i=0){Object.assign(this,{x:t,z:e,heading:i,vx:0,vz:0,spin:0})}go(t,{z:e=this.z,...i}={}){return this.goal={x:t,z:e,...i},()=>!this.goal}chase(t,e){return this.goal={...e,at:t},()=>!this.goal}halt(){this.goal=null}flow(t,e){for(let[i,[n,s]]of Object.entries(e))this.motion[i]=Me(this.motion[i],n,s,t)}distance(){let{goal:t}=this;if(t.at)[t.x,t.z]=t.at();let e=t.x-this.x,i=t.z-this.z;return{dx:e,dz:i,left:Ht(e,i)}}reached(t,{near:e,slow:i,most:n}){let{goal:s}=this,r=t<(s.near??e),a=s.near||Ht(this.vx,this.vz)<i;if(!r||!a)return!1;return this.stand=s.face??pt(this.heading,-n,n),this.goal=null,!0}course({dx:t,dz:e,left:i},{near:n}){let s=pt(xi(t,e),-kd,kd),r=this.speedTo(i,Jt(ei(s-this.heading)));return{wx:t/i*r,wz:e/i*r,face:i<n?this.heading:s}}steer(t,e){let i={wx:0,wz:0,face:this.stand},n=this.goal&&this.distance(),{wx:s,wz:r,face:a}=n&&!this.reached(n.left,e)?this.course(n,e):i,o=Ht(s-this.vx,r-this.vz);if(o>0.00001){let l=St(o,t)/o;this.vx+=(s-this.vx)*l,this.vz+=(r-this.vz)*l}return a}glide(t){this.x+=this.vx*t,this.z+=this.vz*t}veer(t,e,i,n=9){if(this.twirl)return this.turnOn(this.twirl,i);this.spin=Me(this.spin,pt(ei(t-this.heading)*n,-e,e),16,i),this.heading+=this.spin*i}turnOn(t,e){if(t.t=St(t.time,t.t+e),this.heading=t.from+t.spin*ni(0,1,t.t/t.time),this.spin=0,t.t<t.time)return;this.heading=ei(this.heading),this.twirl=null}jump(t=0.4,e=0){if(this.air)return;if(this.air={y:0,vy:_e(2*Je*t),top:t,stay:0},e)this.whirl(e,2*_e(2*t/Je))}hover(t,e,i=0){if(this.air={y:this.height,vy:0,top:t,stay:e},i)this.whirl(i,e+_e(2*t/Je))}whirl(t,e){this.twirl={from:this.heading,spin:t,t:0,time:e}}tumble(t,e){this.flip={by:t*Kt,t:0,angle:0,time:e}}tumbling(t){let{flip:e}=this;if(!e)return 0;if(e.t+=t,e.angle=e.by*ni(0,1,e.t/e.time),e.t<e.time)return e.angle;return this.flip=null,0}fall(t){let{air:e}=this;if(!e)return;if(e.stay>0){e.stay-=t,e.y=Me(e.y,e.top+tt(this.time*9)*0.02,7,t);return}if(e.vy-=Je*t,e.y+=e.vy*t,e.y<=0&&e.vy<=0)this.land(-e.vy)}land(t){this.air=null,this.landed(t)}landed(t){if(this.kick("stretch",-St(3.4,t*0.75)).kick("ears",-t*0.8),t<=cy)return;this.world.bits.dust(this,{force:St(1,t/5),wide:this.constructor.girth+0.12})}*walkTo(t,e){yield this.go(t,e),yield 0.08}*hop(t=0.32,e=0){yield this.hold(0.12,{crouch:0.55,stretch:-0.12,ears:-0.5}),this.set({crouch:0,stretch:0.08,ears:0.6}),this.jump(t,e),yield()=>!this.air,yield this.hold(0.09,{stretch:0,ears:0,crouch:0.18}),this.set({crouch:0})}}var uy=new Wi(new w(0,1,0),4);function dy(t,e,i){let n={};for(let{name:s,parent:r,at:a}of t.bones){let o=new Ps,l=s.startsWith("foot")?e:i;if(o.name=s,o.rest=new w(...a),r)o.rest.sub(new w(...t.at(r)));o.position.copy(o.rest),(r?n[r]:l).add(o),n[s]=o}return n}function Gd(t,e,i){let n=new Or(t,e);return n.frustumCulled=!1,n.boundingSphere=uy,n.bind(i,new Ut),n}function Hd({clay:t,face:e,geometry:i,seats:n}){let s=new fi,r=new fi;s.add(r);let a=dy(t,s,r);s.updateMatrixWorld(!0);let o=new Is(t.bones.map(({name:d})=>a[d])),l=aa();cs(l,t,i.userData.layers),Dd(l,e,n);let h=Gd(i,l,o),u=Gd(i,hs(l),o);return u.renderOrder=1,s.add(h,u),{holder:s,root:r,bone:a,mesh:h,line:u}}var fy=0.6,py=[0,0,0],Ln=new w,us=new w,la=new w,Vd=new w,Yl=new ae,Zl=new ae,ha=new ae,my=new Xe;function gy(t){if(t.length===3)return ha.setFromEuler(my.set(...t));let[e,i,n,s]=t;return ha.setFromAxisAngle(us.set(e,i,n),s)}class Wd{constructor(t,e,i){this.bone=t,this.feelers=e,this.length=i.length(),this.axis=i.normalize(),this.from=new w,this.tip=null,this.speed=new w}aim(t){if(this.bone.parent.getWorldQuaternion(Yl),Ln.setFromMatrixPosition(this.bone.matrixWorld),Zl.copy(Yl).multiply(gy(t)),us.copy(this.axis).applyQuaternion(Zl),la.copy(Ln).addScaledVector(us,this.length),this.tip&&this.tip.distanceToSquared(la)<=4)return;this.tip=la.clone(),this.from.copy(Ln),this.speed.set(0,0,0)}pull(t,e,i){let n=Kt*e,s=n*n*t,r=1+2*i*n*t+s*t;this.speed.addScaledVector(la.sub(this.tip),s).divideScalar(r),this.tip.addScaledVector(this.speed,t).sub(Ln)}limit(t){let e=this.tip.angleTo(us),i=t*0.55,n=t-i;if(this.tip.normalize(),e<=i)return;let s=i+n*(1-ke((i-e)/n));this.tip.lerp(us,1-s/e).normalize()}swing(t,e,i){if(this.tip.addScaledVector(this.from.sub(Ln),-fy),this.from.copy(Ln),Vd.copy(this.tip),this.pull(t,e.stiff,e.drag),this.limit(e.most),ha.setFromUnitVectors(us,this.tip),this.tip.multiplyScalar(this.length).add(Ln),this.bone.quaternion.copy(Yl).invert().multiply(ha).multiply(Zl),this.bone.updateMatrixWorld(!0),i.turn(this.bone,this.feelers))this.tip.copy(this.axis).multiplyScalar(this.length).applyMatrix4(this.bone.matrixWorld);if(t>0)this.speed.subVectors(this.tip,Vd).divideScalar(t)}}class $l{constructor({name:t,bones:e,tip:i,stiff:n,drag:s},{clay:r,bone:a,feelers:o}){let l=[...e.slice(1).map((h)=>r.at(h)),i];this.name=t,this.stiff=n,this.drag=s,this.most=pt(2.1/e.length,0.34,0.95),this.links=e.map((h,u)=>{let d=new w(...l[u]).sub(new w(...r.at(h)));return new Wd(a[h],o[h],d)})}swing(t,e,i){this.links.forEach((n,s)=>{n.aim(e?.(s)??py),n.swing(t,{stiff:this.stiff*(1+0.12*s),drag:this.drag,most:this.most},i)})}}var Xd=0.02,xy=0.55,_y=new w;function yy({clay:t,feelers:e},i){return["hips","chest"].filter((n)=>e[n]).flatMap((n)=>e[n].map(({at:s})=>({at:s,bone:i[n],y:s.y+t.at(n)[1]})))}class Jl extends ql{static shadow=0.62;constructor(t,e){super(t,e.face);Object.assign(this,e,Hd(e));let{clay:i,bone:n,feelers:s}=this;this.touch=new Dl(e.solids,n),this.ropes=i.ropes.map((r)=>new $l(r,{clay:i,bone:n,feelers:s})),this.belly=yy(e,n),this.sit=i.at("hips")[1]-St(...this.belly.map(({y:r})=>r)),this.breath=oe()*Kt,this.sway=0,this.gaze=new Wl(this),this.expression=new Vl(this),t.scene.add(this.holder)}get throat(){return["head","chest","hips"].filter((t)=>this.bone[t]).map((t)=>this.clay.at(t))}dye(t){Fd(this.mesh.material,this.clay,this.geometry.userData.layers,t)}dispose(){this.world.scene.remove(this.holder),this.mesh.skeleton.dispose(),this.mesh.material.dispose(),this.line.material.dispose()}tick(t){this.time+=t,this.think(t),this.fall(t),this.move(t),this.gaze.step(t),this.follow(t),this.sway+=t*(4.5+5*this.now.wag),this.pose(t),this.extra(t),this.holder.updateMatrixWorld(!0),this.settle();for(let e of this.ropes)e.swing(t,this.lead(e),this.touch);this.expression.step(t)}move(){}extra(){}lead(){return null}squash(){return 1}pose(t){let{bone:e,now:i,motion:n}=this;this.breath+=t*2.6;let s=i.lean+n.pitch,r=e.hips.rest.y-i.crouch*this.legs+n.bob+i.lift,a={breath:tt(this.breath)*0.012,roll:i.tilt+n.roll+Pl(this.time*0.6,1)*0.018,pitch:s,high:r,flat:this.squash(r,s)};if(this.root.position.set(this.x,this.floor,this.z),this.root.rotation.y=this.heading,this.poseHips(a,this.tumbling(t)),e.chest)this.poseChest(a);this.poseHead(a)}poseHips({breath:t,roll:e,pitch:i,high:n,flat:s},r){let{now:a,motion:o}=this,{hips:l}=this.bone,h=pt(this.rise*0.028,-0.06,0.12),u=pt(1+a.stretch+o.stretch+h+t*0.7,0.55,1.6),d=u*s,c=1/_e(d),p=a.side+o.side+Pl(this.time*0.5,2)*0.012;l.position.set(l.rest.x+p,n*u+this.height,l.rest.z+a.ahead),l.rotation.set(i+r,o.twist,e),l.scale.set(c,d,c)}poseChest({breath:t,roll:e}){let{now:i,motion:n,gaze:s,bone:r}=this;r.chest.rotation.set(i.lean*0.3,i.twist+s.twist-n.twist*1.7,-e*0.35),r.chest.scale.set(1+t,1,1+t)}poseHead({breath:t,roll:e,pitch:i,flat:n}){let{now:s,gaze:r}=this,{head:a,chest:o,jaw:l}=this.bone,h=n**0.35,u=o?h/(1+t):h;a.scale.set(u*(1+0.07*s.puff),(1-0.02*s.puff)/(h*h),u),a.position.set(a.rest.x,a.rest.y,a.rest.z+s.headOut);let d=s.headPitch+r.pitch-i*0.62+t*0.8;a.rotation.set(d,s.headYaw+r.yaw,s.headRoll-e*0.5,"YXZ"),l?.rotation.set(pt(s.open,0,1.3)*xy,0,0)}settle(){let{bone:t,touch:e,feelers:i}=this;this.liftBelly(),e.read(),e.shift(t.head,i.head),e.read("head");for(let n of["armL","armR"])if(t[n])e.turn(t[n],i[n])}liftBelly(){let{hips:t}=this.bone,e=St(...this.belly.map(({at:i,bone:n})=>_y.copy(i).applyMatrix4(n.matrixWorld).y));if(e>=Xd)return;t.position.y+=Xd-e,t.updateMatrixWorld(!0)}headAt(t){return t.setFromMatrixPosition(this.bone.head.matrixWorld)}top(){let[,t]=this.clay.at("head");return new w(0,this.face.top-t,0).applyMatrix4(this.bone.head.matrixWorld)}lips(t=0.1,e=0){let[i,n,s]=this.seats.mouth,[r,a,o]=this.clay.at("head");return new w(i-r,n-a-e,s-o+t).applyMatrix4(this.bone.head.matrixWorld)}}var qi={lid:1,bend:1,smile:0.95},Kl=0.95,qd=0.9;class jl extends Jl{static bow={ahead:0.95,wait:0.26,pose:{crouch:0.8,lean:0.42,headPitch:0.3}};*have(t){yield*this.come(t),t.taken=!0,yield*this.take(t),yield*this.chew(),yield*this.swallow()}*come(t,e=this.constructor.bow.ahead+0.1){let i=se(this.x-t.x)||1,n=-i*Kl;this.watch=()=>t,this.set({ears:0.9,pupil:1.2,wag:1,open:0.35,smile:0.9}),yield()=>t.touched,this.kick("stretch",1.4),yield 0.14;let s=t.x+i*e*tt(Kl);yield*this.walkTo(s,{run:!0,z:t.z-e*zt(Kl),face:n}),this.stand=n,yield()=>t.rest}*take(t){yield*this.sniffAt(),yield*this.flick(t)}*sniffAt(t=2){let{pose:e,wait:i}=this.constructor.bow;yield this.hold(i,{...e,open:0,ears:0.2,heed:0,smile:0.5});for(let n=0;n<t;n++)yield this.hold(0.09,{headPitch:e.headPitch+0.1}),yield this.hold(0.09,{headPitch:e.headPitch-0.03})}*flick(t,e=0.9){let{pose:i}=this.constructor.bow;yield this.hold(0.11,{crouch:St(1,i.crouch+0.12),headPitch:i.headPitch+0.14,squint:0.35}),this.set({lean:-0.1,crouch:0,headPitch:-0.24,squint:0}),this.kick("stretch",1.4),yield*this.lob(t,e)}*lob(t,e){t.fly(()=>this.lips(0.02,0.02),e),this.set({heed:0.5,pupil:1.24,open:0.25,ears:0.9}),yield()=>t.left<0.28,this.set({open:1.2,gape:0.9,headPitch:-0.42,crouch:0.12,heed:0}),yield()=>!t.flight,yield*this.snap(t)}*snap(t){t.vanish(()=>this.lips(-0.1,0.02)),this.watch=null,this.set({open:0,gape:0,round:0,headPitch:0.14,crouch:0.3,lean:0}),this.set({squint:0.5,heed:0,cheekL:qd,cheekR:qd,pupil:1,ears:-0.2}),this.kick("stretch",-1.6),this.stand*=0.45,yield 0.05,this.crumbs(t,9),yield 0.16}*pick(t,{size:e=0.66,ahead:i=0.1,down:n=0.12}={}){yield this.hold(0.13,{open:0.7}),t.hold(()=>this.lips(i,n),e),this.watch=null,yield this.hold(0.1,{open:0.12,heed:0,pupil:1}),this.stand*=0.45}*chew(t=5){this.set({...qi,lean:0,crouch:0,squint:0,smile:0.6,ears:0.1,wag:0.9});for(let e=0;e<t;e++){let i=e%2===1,n=i?{cheekL:1,cheekR:0.2}:{cheekL:0.2,cheekR:1};yield this.hold(0.1,{...n,headRoll:i?0.08:-0.08,headPitch:-0.04,open:0.14}),this.kick("stretch",-0.5),yield this.hold(0.11,{headPitch:0.06,open:0})}}*swallow(){this.set({cheekL:0,cheekR:0,headRoll:0,headYaw:0,headPitch:-0.2}),yield this.hold(0.16,{lid:0,bend:0,pupil:1.12,smile:0.3,stretch:0.05,open:0}),this.expression.gulp(0.45,0.075),yield this.hold(0.42,{headPitch:0.1,lid:1,bend:-0.4,stretch:-0.04})}*savor(t){this.stand=0,this.set({lid:0,bend:0,pupil:1.2,smile:0.9,yum:1}),yield this.hold(0.5,{headRoll:0.16,headPitch:-0.04,stretch:0}),this.say(t),this.hearts(4),this.set({...qi,yum:0,headRoll:0,headPitch:0,wag:1.1,blush:0.95,ears:0.6}),yield*this.hop(0.24),this.set(qi);for(let e=0;e<4;e++){let i=e%2?1:-1;yield this.hold(0.17,{tilt:0.09*i,headRoll:-0.12*i,side:0.04*i})}this.relax(),yield 0.2}crumbs({look:t},e=3){this.world.bits.crumbs(this.lips(0.06),t.crumbs,e)}hearts(t){this.world.bits.hearts(this.top(),t)}say(t,e){if(t)this.world.say(this,t,e)}}var Yd={ears:0.9,pupil:1.2,wag:1,open:0.45,smile:0.95,lid:0,bend:0,heed:1},vy={wait:0.14,pose:{lean:0.26,crouch:0,headPitch:0.1}},Zd=2.2,$d=()=>oe()<0.5?1:-1;class ds extends jl{*life(){yield ii(0.4,1.2);for(;;){if(oe()<0.36)yield*this.stroll();else yield*os(this.pastimes()).call(this);this.relax(),yield ii(1,2.6)}}pastimes(){let{peek:t,wonder:e,sniff:i,shakeOff:n,yawn:s,trick:r,skip:a}=this;return[t,t,e,e,i,n,s,r,a]}*stroll(){let{reach:t}=this.world;yield*this.walkTo(pt(this.x+ye(2.6),-t,t),{z:ye(0.3)})}*skip(){yield*this.hop(0.2),yield*this.hop(0.28)}*peek(){let t=$d();this.gaze.dx=0.16*t,yield this.hold(ii(0.8,1.3),{headYaw:0.7*t,headPitch:-0.05,ears:0.6,heed:0}),this.gaze.dx=-0.16*t,yield this.hold(ii(0.8,1.3),{headYaw:-0.65*t}),this.relax(),yield 0.3}*wonder(){let t=$d();yield this.hold(ii(0.9,1.5),{headRoll:0.36*t,ears:0.8,pupil:1.14,smile:0.25}),yield this.hold(ii(0.7,1.1),{headRoll:-0.3*t}),this.relax(),yield 0.3}*sniff(){yield this.hold(0.35,{lean:0.2,headPitch:0.42,crouch:0.35,ears:0.3,heed:0});for(let t=0;t<4;t++)yield this.hold(0.16,{headPitch:0.36+0.1*(t%2),headYaw:t%2?0.16:-0.16});this.relax(),yield 0.35}*shakeOff(){this.set({crouch:0.15,lid:0.9,bend:-0.3,smile:0.2,heed:0});for(let t=0;t<9;t++){let e=(t%2?1:-1)*(1-t/11);yield this.hold(0.075,{headRoll:0.42*e,twist:-0.32*e,tilt:0.12*e})}this.relax(),yield 0.25}*yawn(){yield this.hold(0.18,{headPitch:-0.32,ears:-0.7,squint:0.6,heed:0.2}),yield this.hold(0.95,{open:1.15,round:0.5,lid:0.85,bend:-0.2,stretch:0.05}),yield this.hold(0.25,{open:0,round:0,stretch:0,headPitch:0.06}),this.relax(),yield 0.35}*trick(){yield*this.hop(0.4,Kt)}*arrive(t){this.place(t*(this.world.reach+Zd),0,-t*1.3),yield*this.walkTo(t*0.4,{run:!0})}*hello(){yield*this.hop(0.34),yield*this.greet(),yield*this.life()}*leave(t){this.set({smile:0.8,wag:0.8}),yield this.go(t*(this.world.reach+Zd),{run:!0}),this.world.remove(this)}*greet(){this.stand=0,this.set({smile:0.95,ears:0.7,wag:1,pupil:1.12,open:0.55}),yield*this.wave(),yield this.hold(0.7,{...qi,open:0,headRoll:0.14,wag:1}),this.relax(),yield 0.25}*wave(){this.raise(1),yield this.hold(0.24,{headRoll:0.16,smile:0.9});for(let t=0;t<6;t++)this.raise(t%2?1.15:0.75),yield 0.15;this.raise(0),this.relax("headRoll")}raise(t){this.set({armR:t,tilt:t?-0.05:0})}*pat(t=1){let e=St(6,2+t);this.stand=0,this.set({...qi,crouch:0.22,stretch:-0.04,headPitch:-0.12}),this.set({ears:-0.55,wag:0.9,blush:0.95,heed:0}),this.hearts(e);for(let i=0;i<6;i++){let n=i%2?1:-1;if(i===3)this.hearts(e);yield this.hold(0.36,{headRoll:0.22*n,headYaw:0.14*n,tilt:0.05*n,side:0.035*n})}yield this.hold(0.3,{headRoll:0,headYaw:0,tilt:0,side:0,crouch:0,stretch:0.05,ears:0.5}),this.relax(),yield 0.2}*eat(t,e){yield*this.have(t),yield*this.savor(e)}*feast(t,e){for(let i of t)yield*this.have(i()),this.relax(),yield 0.15;yield*this.party(e)}*party(t){this.stand=0,this.set({pupil:1.2,open:0.7,smile:1,ears:0.9,wag:1}),this.world.bits.confetti(this),this.say(t,3.4),yield*this.hop(0.62,Kt),yield*this.dance(8),yield*this.hop(0.3),this.relax(),yield 0.2}*dance(t){this.set({smile:1,wag:1,heed:0.3});for(let e=0;e<t;e++){let i=e%2?1:-1;this.set(e%4>1?qi:{lid:0,bend:0,open:0.4}),this.set({armL:i>0?1:0.35,armR:i>0?0.35:1}),yield this.hold(0.13,{crouch:0.42,tilt:0.13*i,side:0.07*i,headRoll:-0.2*i,ears:-0.3}),this.kick("stretch",1.1),yield this.hold(0.15,{crouch:0,ears:0.6})}this.relax()}*play(t){let e=this.headAt(new w).y+this.skull.y,i=(n)=>{let s=t.speedTo(e+0.55),r=vt(0,this.world.reach-0.2-n*t.x);t.hit(n*St(1.9,r*Je/(2*s)),s)};this.watch=()=>t,this.set(Yd),this.kick("stretch",1.2),yield()=>t.touched,yield*this.header(t,e,i),yield*this.header(t,e,i),yield*this.header(t,e,()=>t.hit(0,8)),yield*this.finale(t)}*header(t,e,i){let n=se(t.x-this.x)||1,s=vt(this.constructor.girth,this.skull.front)+0.38,r=()=>n*(t.x+t.vx*t.due(e))-s,a=()=>[n*vt(n*this.x,r()),t.z-0.08];yield this.chase(a,{run:!0,face:n*1.2,near:0.12}),yield()=>t.due(e)<0.2,yield this.hold(0.12,{lean:-0.14,crouch:0.35,headPitch:-0.16});let o=!t.due(e),{pose:l,wait:h}=o?this.constructor.bow:vy;if(this.set({...l,headOut:0.14,open:0.1}),yield this.touching(t,h+0.06),i(n),o)yield this.hold(0.11,{lean:l.lean*0.6,headPitch:l.headPitch*0.5,crouch:0.2});yield this.hold(0.16,{...Yd,tail:0,lean:-0.06,crouch:0,headPitch:-0.2,headOut:0.05}),this.set({lean:0,headPitch:0,headOut:0})}touching(t,e){let i=this.time+e;return t.on=null,()=>t.on===this||this.time>i}*finale(t){this.go(t.x,{run:!0,z:t.z-this.clay.at("head")[2]-this.skull.z,face:0}),yield()=>t.vy<0,t.on=null,yield()=>t.on===this||t.rest,t.hit(this.x>0?-0.9:0.9,5.2),this.kick("stretch",-2.6),yield this.hold(0.16,{...qi,crouch:0.3}),t.leave(1.5),this.watch=null,this.set({crouch:0}),yield*this.hop(0.42,Kt),yield this.hold(0.7,{...qi,wag:1.1}),this.relax(),yield 0.2}}var by={start:0.15,roll:1,side:1,twist:1,nod:0},Sy={start:0.12,roll:0.5,side:0.4,twist:0.55,nod:0.03},My={near:0.05,slow:0.35,most:0.45},wy=[["armL",1],["armR",-1]];class Ct extends ds{static gait={walk:{speed:1.05,stride:0.72,lift:0.12,duty:0.6,bob:0.03,roll:0.075,twist:0.1,lean:0.03},run:{speed:2.7,stride:1.18,lift:0.2,duty:0.4,bob:0.13,roll:0.05,twist:0.12,lean:0.17},push:7,turn:7};constructor(t,e){super(t,e);this.phase=0,this.fast=0,this.speed=0,this.four=!!this.bone.footFL,this.feet=Object.keys(this.bone).filter((i)=>i.startsWith("foot")).map((i)=>new zl(this,i))}get legs(){return vt(0,this.clay.at("hips")[1]-this.sit-0.03)+0.16*this.sit}toBody({x:t,y:e,z:i}){let n=zt(this.heading),s=tt(this.heading),r=t-this.x,a=i-this.z;return[r*n-a*s,e,r*s+a*n]}toWorld([t,e,i]){let n=zt(this.heading),s=tt(this.heading);return new w(this.x+t*n+i*s,e,this.z-t*s+i*n)}foot(t){return this.feet.find((e)=>e.name===t)}letGo(){for(let t of this.feet)t.release()}run(t){this.letGo(),super.run(t)}place(t,e,i){super.place(t,e,i);for(let n of this.feet)n.stand()}landed(t){super.landed(t);for(let e of this.feet)e.land()}raise(t){if(!this.four)return super.raise(t);let e=this.foot("footFR"),{half:i,front:n}=this.skull,[s,r]=e.rest,a=vt(Jt(s)*1.7,i[0]*0.95)+0.05,o=this.clay.at("chest")[1]*(0.25+t);if(t)e.hold([e.side*a,o,r+0.3+0.35*vt(0,n-r-0.3)]);else e.release();this.set(t?{side:0.045,tilt:0.05}:{side:0,tilt:0})}move(t){let{gait:e}=this.constructor,i=!!this.goal,n=this.steer(e.push*t,My);if(i||!this.air)this.glide(t);this.veer(n,e.turn,t),this.pace=Ht(this.vx,this.vz),this.fast=Me(this.fast,ni(e.walk.speed*1.05,e.run.speed*0.8,this.pace),9,t),this.stride(t),this.swayAlong(t)}speedTo(t,e){let{walk:i,run:n,push:s}=this.constructor.gait,{speed:r}=this.goal.run?n:i;return St(r,_e(2*s*0.55*t)+0.05)*pt(1.35-e*1.1)}mix(t){let{walk:e,run:i}=this.constructor.gait;return ti(e[t],i[t],this.fast)}stride(t){let e=this.mix("stride"),i=this.pace/e,n=this.pace>0.12;if(n&&!this.air)this.phase=Os(this.phase+i*t);let{phase:s}=this,r={phase:s,long:e,rate:i,moving:n,running:this.fast>0.5,duty:this.mix("duty"),lift:this.mix("lift")};for(let a of this.feet)a.tick(r,t)}swayAlong(t){let e=this.four?Sy:by,i=ni(0.1,0.7,this.pace)*(this.air?0.2:1),n=this.phase*Kt,s=Os(this.phase*2+e.start),r=ti(0.5-0.5*zt(Kt*s),4*s*(1-s),this.fast),a=tt(n*2)*e.nod*this.fast;this.flow(t,{bob:[r*this.mix("bob")*i,40],stretch:[(r-0.45)*ti(0.03,0.1,this.fast)*i,40],roll:[tt(n+0.5)*this.mix("roll")*e.roll*i,24],side:[-tt(n+0.5)*0.03*e.side*i,24],twist:[-tt(n+0.2)*this.mix("twist")*e.twist*i,24],pitch:[(this.mix("lean")+a)*i+this.braking(t),13]})}braking(t){let e=this.speed;return this.speed=this.vx*tt(this.heading)+this.vz*zt(this.heading),pt((this.speed-e)/vt(t,0.001)*0.022,-0.2,0.16)}squash(t,e){return ti(1,pt((t-0.03)/this.sit,0.6,1),vt(0,zt(e))**2)}pose(t){if(super.pose(t),this.flip)this.flipFeet(this.flip.angle);if(this.bone.armL)this.poseArms()}flipFeet(t){let e=new ae().setFromAxisAngle(new w(zt(this.heading),0,-tt(this.heading)),t),i=new w(this.x,this.floor+this.bone.hips.position.y,this.z);for(let n of this.feet)n.flip(i,e)}poseArms(){let{now:t,bone:e}=this,i=ti(0.35,0.8,this.fast)*ni(0.1,0.8,this.pace)*tt(this.phase*Kt);for(let[n,s]of wy){let r=s*(t[n]*2.1+0.05*tt(this.time*2.1));e[n].rotation.set(s*i-t.armFront,s*t[n]*0.5,r,"ZXY")}}settle(){super.settle();for(let t of this.feet)t.settle(this)}lead({name:t,links:e}){if(t.startsWith("tail"))return this.wagging(St(1,3/e.length));if(t.startsWith("ear"))return this.perked(t.endsWith("L")?1:-1);return null}wagging(t){let{now:e,sway:i,phase:n,pace:s}=this,r=(0.1+0.42*e.wag)*t,a=0.16*pt(s);return(o)=>[e.tail*0.32,tt(i-o*0.7)*r+tt(n*Kt-o*0.6)*a,0]}perked(t){let{ears:e}=this.now,i=t*e*(e<0?0.75:0.16)+this.expression.twitch.of(t);return()=>[-St(0,e)*0.5,0,i]}}var Jd=([t,e,i])=>[-t,e,i],dn=(t,e)=>[["footL",null,t],["armL","chest",e],["footR",null,Jd(t)],["armR","chest",Jd(e)]];function Re([t,e],[i,n],s=0.08){let r={front:!0,from:"chest",z:e},a={front:!1,from:"hips",z:n};return[{...r,name:"footFL",side:1,x:t},{...r,name:"footFR",side:-1,x:-t},{...a,name:"footBL",side:1,x:i},{...a,name:"footBR",side:-1,x:-i}].map((o)=>({...o,at:[o.x,s,o.z]}))}var Ce=(t)=>t.map(({name:e,at:i})=>[e,null,i]);function fs(t,e,{wide:i,ahead:n,r:s}){t.layer("claw","#fff1d6",{line:0.6,keep:!0});for(let{name:r,x:a,z:o}of e)for(let l of[-i,0,i])t.ball(r,[a+l,0.055,o+n-Jt(l)*0.35],s,{melt:0.005})}var Kd=Re([0.25,0.2],[0.25,-0.32],0.07),Ey=[[[0.47,1.19],[0.66,1.37],[0.79,1.5]],[[0.53,0.98],[0.76,1.05],[0.95,1.08]],[[0.49,0.77],[0.69,0.71],[0.83,0.62]]],Ty=[[0,0.72],[1,0.2],[1,0.68]];class Ql extends Ct{static parts={thrill:[1.8,0]};static gait={...Ct.gait,walk:{...Ct.gait.walk,speed:0.9,stride:0.54,lift:0.09,twist:0.14},run:{...Ct.gait.run,speed:2.5,stride:1,lift:0.14,bob:0.09}};static bow={...Ct.bow,pose:{crouch:0.55,lean:0.34,headPitch:0.3}};static bones=[["hips",null,[0,0.45,-0.22]],["chest","hips",[0,0.48,0.04]],["head","chest",[0,0.66,0.16]],...Ce(Kd)];static face={from:[0,0.93,0.22],top:1.5,eyes:{yaw:0.64,pitch:0.16,size:[0.102,0.126],iris:"#4a2438"},mouth:{pitch:-0.18,width:0.18,smile:0.85,deep:0.1,wrap:0.5,jaw:0.2},cheeks:{yaw:0.88,pitch:-0.16,size:0.11,color:"#ff6c8e",blush:0.55}};ripple=0;static body(t){t.layer("body","#ffb3c7"),t.ball("hips",[0,0.45,-0.24],[0.31,0.29,0.35]),t.ball("chest",[0,0.48,0.05],[0.33,0.31,0.3],{melt:0.28}),t.ball("head",[0,0.93,0.22],[0.6,0.45,0.45],{taper:-0.08,melt:0.1});for(let r of Kd)this.leg(t,r);let e=[[0,0.45,-0.46],[0,0.45,-0.74],[0,0.48,-1.02],[0,0.52,-1.26]],i={along:[1,0,0],by:0.55};t.swing("tail",e,[0.2,0.15,0.11,0.07],{parent:"hips",bones:4,melt:0.14,stiff:3,drag:0.45,flat:i});let n=[[0,0.51,-0.5],[0,0.51,-0.78],[0,0.52,-1.04],[0,0.55,-1.27]],s={melt:0.05,flat:{along:[1,0,0],by:0.34}};t.rope(["tail0","tail1","tail2","tail3"],n,[0.15,0.22,0.19,0.12],s),t.layer("gill","#f4648f"),t.both((r,a)=>{Ey.forEach((o,l)=>this.gill(t,`gill${a}${l}`,o.map(([h,u],d)=>[h*r,u,0.14-d*0.07])))})}static leg(t,{name:e,from:i,x:n,z:s}){let r=[[0.07,0.17],[-0.07,0.17],[0,0.2]];t.limb([i,e],[[n*0.85,0.34,s],[n*1.08,0.1,s+0.03]],[0.125,0.09],{melt:0.09}),t.ball(e,[n*1.1,0.065,s+0.08],[0.12,0.065,0.13],{melt:0.05});for(let[a,o]of r)t.ball(e,[n*1.1+a,0.055,s+o],0.048,{melt:0.04})}static gill(t,e,i){t.swing(e,i,[0.066,0.05,0.036],{parent:"head",bones:2,melt:0.05,stiff:2.6,drag:0.34});for(let[n,s]of Ty){let[r,a]=[i[n],i[n+1]],[o,l,h]=r.map((p,y)=>p+(a[y]-p)*s),u=Ht(a[0]-r[0],a[1]-r[1]),[d,c]=[(a[0]-r[0])/u,(a[1]-r[1])/u];for(let p of[0.09,-0.09]){let y=[o-c*p+d*0.13,l+d*p+c*0.13,h];t.limb([`${e}${n}`],[[o,l,h],y],[0.044,0.035],{melt:0.022})}}}static marks(t){t.paint("#f5779f",[0,0.53,-1.06],[0.4,0.34,0.52]),t.paint("#fba2bb",[0,0.47,-0.9],[0.4,0.12,0.4]),t.paint("#ffd9e3",[0,0.3,0.3],[0.24,0.34,0.34])}extra(t){this.ripple+=t*(3+13*this.now.thrill)}lead({name:t}){return t.startsWith("gill")?this.fanned(t):this.waving()}fanned(t){let e=t[4]==="L"?1:-1,i=Number(t[5]),{ears:n,thrill:s}=this.now,r=0.07+0.3*s;return(a)=>[0,0,e*(n*0.34+tt(this.ripple-i*0.9-a*0.8)*r)]}waving(){let{lean:t,thrill:e,wag:i}=this.now,n=vt(0,-t)*0.8+(this.air?0.16:0),s=0.08+0.14*i;return(r)=>[n,tt(this.sway-r*0.9)*s+tt(this.time*17-r*1.3)*0.34*e,0]}*trick(){this.stand=0.95,yield this.hold(0.3,{crouch:0.4,pupil:1.2,smile:1,ears:0.6,heed:0}),this.set({crouch:0.1,open:0.45,ears:1});for(let t=0;t<10;t++){let e=t%2?1:-1;yield this.hold(0.07,{headYaw:0.3*e,headRoll:0.14*e,thrill:St(1,t/3)}),yield this.hold(0.07,{twist:0.2*e,side:0.05*e,tilt:-0.07*e})}this.set({headYaw:0,headRoll:0,twist:0,side:0,tilt:0}),yield this.hold(0.16,{open:0,crouch:0.55,stretch:-0.1}),this.set({crouch:0,stretch:0.08,lid:1,bend:1,open:0.4,blush:0.95}),this.jump(0.26),yield()=>!this.air,this.hearts(2),yield this.hold(0.7,{thrill:0,stretch:0,open:0,headRoll:0.18,ears:0.4}),this.relax(),yield 0.2}*take(t){this.set({crouch:0.35,lean:0.12,headPitch:0.16,headRoll:0.2}),yield this.hold(0.45,{pupil:1.24,open:0,smile:0.6,thrill:0.3}),yield this.hold(0.16,{headRoll:0,stretch:-0.1,crouch:0.55,squint:0.3}),this.set({stretch:0.06,crouch:0.3,squint:0,open:1.2,gape:1}),yield this.hold(0.2,{round:0.7,ears:1,thrill:1,headOut:0.05}),t.fly(()=>this.lips(0,0.02),0.1,{turns:0,small:0.45}),yield()=>!t.flight,this.set({headOut:0,stretch:0}),yield*this.snap(t),this.set({thrill:0.7})}*savor(t){this.set({thrill:0}),yield*super.savor(t)}}var Ay={near:0.04,slow:1,most:0.45},Ry=0.06;class Nn extends Ct{static gait={...Ct.gait,turn:8,hop:{long:0.72,high:0.2,pause:0.13},dash:{long:1.25,high:0.3,pause:0.05}};load=0;pause=null;way=null;move(t){let e=this.leap(t);this.glide(t),this.veer(e,this.constructor.gait.turn,t),this.stride(t),this.swayAlong(t)}leap(t){let{stand:e}=this;if(this.load=0,!this.air)this.vx=this.vz=0;if(!this.goal)return e;let{dx:i,dz:n,left:s}=this.distance(),r=pt(xi(i,n),-1.32,1.32);if(this.air)return this.way??r;if(this.reached(s,Ay))return this.pause=0,e;return this.way=r,this.gather({dx:i,dz:n,left:s},t),r}gather({dx:t,dz:e,left:i},n){let{hop:s,dash:r}=this.constructor.gait,{long:a,high:o,pause:l}=this.goal.run?r:s;if(this.pause=(this.pause??l)-n,this.load=this.pause<0.1?1:0.3,this.pause>0||Jt(ei(this.way-this.heading))>=0.9)return;let h=i/vt(1,as(i/a)),u=o*pt(0.45+0.55*h/a,0.4,1.15),d=2*_e(2*u/Je);this.jump(u),this.vx=t/i*(h/d),this.vz=e/i*(h/d),this.pause=l}landed(t){super.landed(t);let{goal:e}=this;if(e&&Ht(e.x-this.x,e.z-this.z)<Ry)this.x=e.x,this.z=e.z;this.vx=this.vz=0}swayAlong(t){let e=St(1,Ht(this.vx,this.vz));this.flow(t,{roll:[0,12],side:[0,12],twist:[0,12],bob:[-0.075*this.load,26],stretch:[-0.07*this.load,26],pitch:[pt(-this.rise*0.075,-0.24,0.24)*e,16]})}}var Cy={lean:-0.6,crouch:0.4,headPitch:0.36};function Py(t,e){for(let i of t.feet.filter(({front:n})=>n)){let n=()=>{let[s,r,a]=e();return[s+i.side*0.19,vt(0.1,r-0.07),a+0.03]};i.hold(n,-0.9)}}function*Iy(t,e,{headPitch:i}){for(let n=1;n<=3;n++){t.set({cheekL:0.2*n,cheekR:0.2*n});for(let s=0;s<6;s++){if(s%3===2)t.crumbs(e,2);yield t.hold(0.06,s%2?{open:0,headPitch:i+0.05}:{open:0.4,headPitch:i-0.03})}e.bite(n),t.set({lid:n===2?1:0,bend:1})}}function*ca(t,e,i=Cy){let n=null,s=()=>n??t.toBody(t.lips(0.1,0.14));yield*t.sniffAt(1),Py(t,s),yield*t.pick(e),yield t.hold(0.42,{...i,ears:0.4}),n=s(),e.hold(()=>t.toWorld(n)),yield t.hold(0.24,{pupil:1.12,smile:0.5}),yield*Iy(t,e,i),yield 0.1,e.clear(),t.letGo(),yield t.hold(0.24,{open:0,headPitch:0.05,lean:0,crouch:0.2,cheekL:0.8,cheekR:0.8})}var th="#ffffff",jd=Re([0.15,0.24],[0.24,-0.1],0.07);class eh extends Nn{static bow={...Nn.bow,ahead:1.03};static shadow=0.56;static bones=[["hips",null,[0,0.42,-0.2]],["chest","hips",[0,0.48,0.06]],["head","chest",[0,0.66,0.16]],...Ce(jd)];static face={from:[0,0.94,0.2],top:1.7,eyes:{yaw:0.54,pitch:0.02,size:[0.1,0.135],iris:"#8a5238"},mouth:{pitch:-0.32,width:0.085,cat:1,smile:0.55,deep:0.07,wrap:0.26,jaw:0.24},cheeks:{yaw:0.84,pitch:-0.2,size:0.1,blush:0.5}};static body(t){t.layer("body","#f3dcc4"),t.ball("hips",[0,0.42,-0.2],[0.37,0.38,0.38]),t.ball("chest",[0,0.46,0.08],[0.29,0.3,0.27],{melt:0.26}),t.ball("head",[0,0.94,0.2],[0.48,0.43,0.43],{taper:-0.1,melt:0.1}),t.both((i,n)=>{let s=[[0.15*i,1.28,0.14],[0.2*i,1.55,0.06],[0.24*i,1.88,0.02]],r={along:[0.2*i,0,1],by:0.55};t.ball("head",[0.085*i,0.82,0.58],[0.1,0.08,0.085],{melt:0.08}),t.swing(`ear${n}`,s,[0.1,0.125,0.07],{parent:"head",bones:2,melt:0.06,stiff:2.6,drag:0.32,flat:r})});for(let i of jd)this.leg(t,i);let e={parent:"hips",bones:1,melt:0.05,stiff:4.5,drag:0.3};t.swing("tail",[[0,0.44,-0.5],[0,0.5,-0.66]],[0.13,0.15],e),t.layer("nose","#f08a8f",{line:0,shine:!0}).ball("head",[0,0.895,0.645],[0.044,0.031,0.03])}static leg(t,{name:e,from:i,front:n,x:s,z:r}){let{back:a,radii:o,ahead:l,paw:h}=n?{back:0.06,radii:[0.1,0.085],ahead:0.04,paw:[0.095,0.07,0.12]}:{back:0.08,radii:[0.19,0.12],ahead:0.12,paw:[0.11,0.075,0.2]};t.limb([i,e],[[s*0.95,0.3,r-a],[s,0.1,r]],o,{melt:0.1}),t.ball(e,[s,0.07,r+l],h,{melt:0.06})}static marks(t){t.paint(th,[0,0.42,0.3],[0.2,0.27,0.24],{fur:[15,0.09]}),t.paint(th,[0,0.5,-0.72],[0.24,0.24,0.2]),t.paint(th,[0,0.8,0.62],[0.22,0.13,0.2]),t.paint("#ffb9b9",[0.21,1.6,0.17],[0.065,0.24,0.11],{both:!0,turn:[0,0,-0.14]})}*trick(){this.set({smile:1,pupil:1.2,ears:0.8});for(let t of[Kt,0,-Kt]){let e=t?{twist:0,tilt:0}:{twist:0.5,tilt:0.3};yield this.hold(0.13,{crouch:0.6,ears:-0.4}),this.set({...e,crouch:0,ears:0.8,lid:1,bend:1}),this.jump(t?0.6:0.38,t),yield()=>!this.air,this.set({twist:0,tilt:0})}this.hearts(2),yield 0.6,this.relax(),yield 0.2}*take(t){yield*ca(this,t)}}var ih="#7d523d",Qd=Re([0.25,0.14],[0.28,-0.52]),tf=[0,1.49,0.27],ef=5,Ly=0.85,ps=new w,ua=new w,nf=new ae;class nh extends Ct{static mood={lid:0.4,bend:-0.25,smile:0.35,wag:0,heed:0.6};static tempo=0.75;static gait={...Ct.gait,walk:{...Ct.gait.walk,speed:0.75,stride:0.5,lift:0.08,duty:0.66,bob:0.02,roll:0.06,twist:0.07},run:{...Ct.gait.run,speed:2.4,stride:1,lift:0.13,bob:0.08}};static bow={...Ct.bow,ahead:1.1};static shadow=0.72;static bones=[["hips",null,[0,0.55,-0.34]],["chest","hips",[0,0.6,0.02]],["head","chest",[0,0.84,0.2]],["orange","head",tf],...Ce(Qd)];static face={from:[0,1.02,0.33],top:1.72,eyes:{yaw:0.53,pitch:0.28,size:[0.1,0.126],iris:"#6b4028",flat:0.72,roll:-0.2},mouth:{from:[0,0.93,0.56],pitch:-0.3,width:0.1,cat:0.8,smile:0.35,wrap:0.25,deep:0.08,jaw:0.22},cheeks:{yaw:0.95,pitch:-0.14,size:0.11,blush:0.4}};toss=null;hit=9;trail=null;static body(t){t.layer("body","#c1916a"),t.ball("hips",[0,0.6,-0.37],[0.43,0.43,0.44]),t.ball("chest",[0,0.58,0.02],[0.4,0.39,0.38],{melt:0.32}),t.ball("head",[0,1.04,0.27],[0.4,0.36,0.36],{soft:2.3,melt:0.16}),t.ball("head",[0,0.93,0.59],[0.235,0.215,0.235],{soft:2.6,melt:0.11}),t.both((e,i)=>{let s={parent:"head",bones:1,melt:0.04,stiff:5,drag:0.35,flat:{along:[0.3*e,0,1],by:0.6}};t.swing(`ear${i}`,[[0.27*e,1.31,0.12],[0.3*e,1.385,0.1]],[0.095,0.085],s)});for(let{name:e,from:i,x:n,z:s}of Qd)t.limb([i,e],[[n*0.92,0.4,s],[n,0.12,s+0.01]],[0.15,0.11],{melt:0.08}),t.ball(e,[n,0.07,s+0.06],[0.125,0.075,0.15],{melt:0.05});this.fruit(t)}static fruit(t){let e=[[0.01,1.63,0.27],[0.1,1.67,0.29],[0.2,1.63,0.3]],i={along:[0,1,0.2],by:0.55};t.layer("orange","#ff9b2f",{shine:!0,keep:!0}).ball("orange",tf,[0.15,0.132,0.15]),t.layer("stem","#7a5a30",{keep:!0}),t.limb(["orange"],[[0,1.6,0.27],[0,1.66,0.27]],[0.035,0.036],{melt:0.01}),t.layer("leaf","#57b35a",{keep:!0}).rope(["orange"],e,[0.036,0.078,0.036],{melt:0.01,flat:i})}static marks(t){t.paint("#8a5f45",[0,1.045,0.8],[0.12,0.072,0.11]),t.paint("#4f3226",[0.058,1.047,0.815],[0.022,0.016,0.06],{both:!0,turn:[0,0,0.45]}),t.paint("#dcb48e",[0,0.81,0.66],[0.22,0.12,0.22]),t.paint(ih,[0.295,1.385,0.17],[0.038,0.048,0.07],{both:!0}),t.paint(ih,[0,0,0.18],[0.6,0.13,0.2]),t.paint(ih,[0,0,-0.48],[0.6,0.13,0.2])}extra(t){let{head:e,orange:i}=this.bone;if(e.getWorldPosition(ps),e.getWorldQuaternion(nf).invert(),!this.trail||this.trail.distanceToSquared(ps)>1)this.trail=ps.clone();this.trail.lerp(ps,1-ke(-16*t)),ua.copy(this.trail).sub(ps).multiplyScalar(0.7).clampLength(0,0.06),ua.y=vt(0,ua.y)+this.tossed(t),i.position.copy(i.rest).add(ua.applyQuaternion(nf)),this.hit+=t;let n=0.28*ke(-7*this.hit)*zt(17*this.hit),s=this.toss?.spin??0;i.scale.set(1+n,1-n,1+n),i.rotation.set(0,s,tt(s)*0.35)}tossed(t){let{toss:e}=this;if(!e)return 0;if(e.speed-=ef*t,e.high+=e.speed*t,e.spin+=t*7,e.high>0||e.speed>=0)return e.high;return this.toss=null,this.hit=0,this.kick("stretch",-1.3).kick("headPitch",1.2),0}*trick(){this.stand=0.45,yield this.hold(0.45,{lid:0.45,heed:0,smile:0.3}),yield this.hold(0.3,{headPitch:0.24,crouch:0.18}),yield this.hold(0.1,{headPitch:-0.14,crouch:0}),this.toss={high:0,speed:_e(2*ef*Ly),spin:0},this.watch=()=>{let{x:t,y:e,z:i}=this.bone.orange.getWorldPosition(ps);return{x:t,y:e,z:i+1.2}},yield this.hold(0.3,{lid:0.2,bend:0,headPitch:0}),this.set({heed:0.8,headPitch:-0.16}),yield()=>!this.toss,this.watch=null,yield this.hold(0.45,{heed:0,headPitch:0.04,lid:0.45,bend:-0.25}),yield this.hold(1,{lid:1,bend:0.85,smile:0.7,blush:0.75,headRoll:0.08}),this.relax(),yield 0.2}*take(t){let e=0;yield*this.sniffAt(1),yield*this.pick(t,{size:0.8,ahead:0.2,down:0.05}),t.hold(()=>this.lips(0.2-0.34*e,0.05)),yield this.hold(0.5,{lean:0,crouch:0,headPitch:0.02,lid:0.5,bend:-0.25,open:0});for(let i=1;i<=10;i++){let n=i%2?1:-1;if(e=i/10,i%3===0)this.crumbs(t,2);this.set({open:n>0?0.24:0.04,cheekL:0.09*i,cheekR:0.09*i}),yield this.hold(0.17,{headRoll:0.05*n,headYaw:0.04*n})}t.vanish(()=>this.lips(-0.16,0.05)),yield this.hold(0.1,{open:0})}*chew(){yield*super.chew(3)}}var Vs="#fff6ea",Ws="#dd7a35",sf=Re([0.19,0.2],[0.2,-0.36]);class sh extends Ct{static shadow=0.6;static bones=[["hips",null,[0,0.5,-0.26]],["chest","hips",[0,0.52,0.06]],["head","chest",[0,0.72,0.24]],...Ce(sf)];static face={from:[0,1,0.3],top:1.6,eyes:{yaw:0.5,pitch:0,size:[0.115,0.15],iris:"#4b9a62"},mouth:{pitch:-0.32,width:0.11,cat:1,smile:0.6,wrap:0.3,deep:0.09,jaw:0.18},cheeks:{yaw:0.86,pitch:-0.26,size:0.11}};static body(t){t.layer("body","#ffb45c"),t.ball("hips",[0,0.5,-0.28],[0.34,0.34,0.38]),t.ball("chest",[0,0.52,0.08],[0.31,0.32,0.32],{melt:0.3}),t.ball("head",[0,1,0.3],[0.57,0.47,0.47],{taper:-0.12,melt:0.1}),t.both((n,s)=>{let a={parent:"head",bones:1,melt:0.06,stiff:4,drag:0.35,flat:{along:[0.25*n,0,1],by:0.58}};t.ball("head",[0.095*n,0.86,0.73],[0.12,0.09,0.1],{melt:0.08}),t.swing(`ear${s}`,[[0.32*n,1.28,0.28],[0.42*n,1.58,0.25]],[0.21,0.055],a)});for(let{name:n,from:s,x:r,z:a}of sf)t.limb([s,n],[[r,0.36,a],[r,0.11,a+0.02]],[0.14,0.11],{melt:0.1}),t.ball(n,[r,0.075,a+0.06],[0.125,0.08,0.155],{melt:0.06});let e=[[0,0.58,-0.58],[0,0.6,-0.86],[0,0.86,-1.06],[0.05,1.2,-1]],i={parent:"hips",bones:5,melt:0.1,stiff:1.7,drag:0.4};t.swing("tail",e,[0.1,0.1,0.095,0.085],i),t.layer("nose","#e8706f",{line:0,shine:!0}).ball("head",[0,0.955,0.805],[0.052,0.036,0.035])}static marks(t){t.paint(Vs,[0,0.42,0.3],[0.21,0.33,0.3],{fur:[15,0.09]}),t.paint(Vs,[0,0.8,0.8],[0.27,0.17,0.26],{fur:[18,0.05]}),t.paint(Vs,[0,0,0.3],[0.6,0.13,0.16]),t.paint(Vs,[0,0,-0.3],[0.6,0.11,0.16]),t.paint(Vs,[0.05,1.27,-0.98],[0.2,0.15,0.2]),t.paint("#ffc9c2",[0.38,1.4,0.38],[0.1,0.14,0.1],{both:!0,turn:[0,0,-0.2]}),t.paint(Ws,[0,1.42,0.45],[0.035,0.17,0.3]),t.paint(Ws,[0.12,1.4,0.45],[0.03,0.12,0.3],{both:!0,turn:[0,0,-0.1]});for(let e of[-0.12,-0.32,-0.52])t.paint(Ws,[0,0.86,e],[0.26,0.16,0.035]);t.paint(Ws,[0.56,0.98,0.3],[0.1,0.03,0.16],{both:!0}),t.paint(Ws,[0.54,0.86,0.3],[0.1,0.028,0.14],{both:!0})}*trick(){let t=se(-this.x)||1;this.stand=0.9*t,this.set({crouch:0.85,lean:0.12,headPitch:-0.12,tail:0.4}),yield this.hold(0.7,{pupil:1.24,ears:0.8,smile:0.2,heed:0});for(let e=0;e<9;e++){let i=e%2?1:-1;yield this.hold(0.085,{twist:0.16*i,side:0.05*i,wag:0.8})}this.set({twist:0,side:0,crouch:0,open:0.5}),this.jump(0.55),this.go(this.x+t*1.3,{run:!0,face:0.3*t}),yield()=>!this.air,yield this.hold(0.3,{crouch:0.7,open:0,squint:0.4,smile:0.9}),yield this.hold(0.8,{...this.calm,lid:1,bend:1,smile:0.9,wag:0.9}),this.relax(),yield 0.2}*take(t){let e=se(this.stand)||1,i=this.toBody(t),n=this.foot(e>0?"footFR":"footFL");this.set({lean:0.08,crouch:0.3,headPitch:0.1,headRoll:0.22*e}),yield this.hold(0.34,{open:0,smile:0.2,pupil:1.24,heed:0.8,ears:0.9}),yield*this.prod(t,{paw:n,spot:i,way:e}),yield*this.toss(t,n,i)}*prod(t,{paw:e,spot:[i,n,s],way:r}){for(let a of[{headRoll:-0.22*r,ears:-0.2},{headRoll:0.22*r,ears:0.9}])e.hold([i+e.side*0.05,n+0.42,s-0.12],-0.5),yield 0.2,e.hold([i,n+0.17,s-0.06],0.3),yield 0.1,t.tap(),yield this.hold(0.09,a)}*toss(t,e,[i,n,s]){e.hold([i,n-0.02,s-0.2],0.6),yield this.hold(0.16,{crouch:0.6,headRoll:0}),e.hold([i*0.8,n+0.75,s-0.1],-0.9),this.set({crouch:0,lean:-0.06}),this.kick("stretch",1.2),yield 0.04;let r=this.lob(t,1.05);yield r.next().value,e.release(),yield*r}}var Ny={near:0.08,slow:0.4,most:0.5};class Li extends ds{static swim={cruise:1.15,dash:2.8,push:3.4,turn:5.5,high:0.42,bob:0.07,beat:1.1,sway:0.16};static bow={...ds.bow,ahead:0.85,pose:{crouch:0.55,lean:0.5,headPitch:0}};static shadow=0.55;stand=0.35;beat=0;effort=0;paddle=0;get legs(){return this.constructor.swim.high+0.02}move(t){let{swim:e}=this.constructor,i=this.steer(e.push*t,Ny);this.glide(t),this.veer(i,e.turn,t,6),this.pace=Ht(this.vx,this.vz),this.swayAlong(t,e)}speedTo(t,e){let{cruise:i,dash:n,push:s}=this.constructor.swim;return St(this.goal.run?n:i,_e(1.5*s*t)+0.09)*pt(1.3-e,0.06,1)*(1+0.14*tt(this.beat*2))}swayAlong(t,{dash:e,beat:i,high:n,bob:s,sway:r}){let a=pt(this.pace/e+(this.air?0.5:0))+St(0.35,Jt(this.spin)*0.08);this.effort=Me(this.effort,a,6,t),this.beat+=t*Kt*i*(1+2*this.effort),this.paddle+=t*(3.2+5*this.effort);let o=tt(this.time*1.7)*s+tt(this.time*0.9+2)*s*0.4,l=0.05*this.effort-this.rise*0.09-zt(this.time*1.7)*0.03;this.floor=n+o*(1-this.now.crouch),this.flow(t,{roll:[pt(-this.spin*0.07,-0.3,0.3),8],pitch:[pt(l,-0.5,0.5),9],twist:[tt(this.beat+0.9)*r*(0.25+0.75*this.effort),30]})}landed(t){this.kick("stretch",-St(3,t*0.6))}lead({name:t}){if(t.startsWith("tail"))return this.beating();if(t.startsWith("fin"))return this.paddling(t.endsWith("L")?1:-1);return null}beating(){let{now:t,effort:e,beat:i}=this,{sway:n}=this.constructor.swim;return(s)=>[t.tail*0.24,tt(i-(s+1)*0.75)*(n+(0.26+0.07*s)*(0.25+e)),0]}paddling(t){let{now:e,effort:i,paddle:n}=this,s=t>0?e.armL:e.armR;return(r)=>[0,0,t*(0.12+s*1.35+tt(n-r*0.6)*(0.2+0.1*i))]}}var Dy="#fffaf2",da="#3a2b38",Uy=[[0.02,0.075],[-0.42,0.055]];class rh extends Li{static bones=[["hips",null,[0,0.62,-0.1]],["head","hips",[0,0.64,0.12]]];static face={from:[0,0.66,0.2],top:1.35,eyes:{yaw:0.52,pitch:0.14,size:[0.115,0.145],iris:"#7a4a2a"},mouth:{pitch:-0.2,width:0.13,smile:0.8,deep:0.08,wrap:0.34,jaw:0.2},cheeks:{yaw:0.8,pitch:-0.14,size:0.09,color:"#ff5f4a"}};static body(t){let e=(s)=>({along:[1,0,0],by:s});t.layer("body","#ff8a3c"),t.ball("head",[0,0.66,0.22],[0.42,0.5,0.46]),t.ball("hips",[0,0.66,-0.16],[0.34,0.45,0.44],{melt:0.3});let i=[[0,0.64,-0.5],[0,0.64,-0.72],[0,0.64,-0.92],[0,0.64,-1.12]];t.swing("tail",i,[0.2,0.13,0.17,0.24],{parent:"hips",melt:0.12,stiff:3,drag:0.5,flat:e(0.42)});let n=[[0,1.08,0.12],[0,1.2,-0.08],[0,1.1,-0.34]];t.rope(["hips"],n,[0.12,0.16,0.08],{melt:0.08,flat:e(0.4)}),t.rope(["hips"],[[0,0.22,-0.08],[0,0.12,-0.26]],[0.1,0.07],{melt:0.08,flat:e(0.45)}),t.both((s,r)=>{let a=[[0.36*s,0.56,0.12],[0.55*s,0.5,0],[0.7*s,0.46,-0.1]],o={along:[0.4*s,0.75,0.55],by:0.42};t.swing(`fin${r}`,a,[0.09,0.15,0.1],{parent:"head",bones:2,melt:0.06,stiff:4,drag:0.45,flat:o})})}static marks(t){for(let[e,i]of Uy)t.paint(da,[0,0.66,e],[0.9,0.9,i+0.028]),t.paint(Dy,[0,0.66,e],[0.9,0.9,i]);t.paint(da,[0,0.64,-1.26],[0.4,0.4,0.1]),t.paint(da,[0,1.42,-0.1],[0.3,0.17,0.5]),t.paint(da,[0.82,0.44,-0.18],[0.14,0.2,0.2],{both:!0})}*trick(){yield this.hold(0.25,{crouch:0.6,lean:0.25,pupil:1.2}),this.tumble(-1,0.75),this.effort=1,yield this.hold(0.75,{crouch:0,lean:0,lift:0.5,open:0.5,smile:1,armL:0.7,armR:0.7}),this.kick("stretch",-1.2),this.hearts(2),yield this.hold(0.7,{lift:0,open:0,lid:1,bend:1}),this.relax(),yield 0.2}}var fn="#fff8ee",rf=Re([0.21,0.17],[0.23,-0.55],0.07);class ah extends Ct{static parts={shimmy:[1.8,0],blep:[3.4,0.25]};static tempo=1.15;static gait={...Ct.gait,walk:{...Ct.gait.walk,speed:0.95,stride:0.42,lift:0.085,duty:0.56,bob:0.028,roll:0.13,twist:0.17},run:{...Ct.gait.run,speed:2.7,stride:0.82,lift:0.13,bob:0.09,roll:0.09,twist:0.16}};static bow={...Ct.bow,ahead:1.25};static shadow=0.66;static bones=[["hips",null,[0,0.46,-0.46]],["chest","hips",[0,0.48,0.06]],["head","chest",[0,0.74,0.22]],["tongue","head",[0,0.8,0.86]],...Ce(rf)];static face={from:[0,0.97,0.3],top:1.75,eyes:{yaw:0.49,pitch:0.05,size:[0.1,0.132],iris:"#6b3d28"},mouth:{from:[0,0.85,0.62],pitch:-0.24,width:0.11,cat:0.6,smile:0.7,wrap:0.22,deep:0.085,jaw:0.26},cheeks:{yaw:0.86,pitch:-0.2,size:0.11,blush:0.45}};beat=0;static body(t){t.layer("body","#f2ab5c"),t.ball("hips",[0,0.49,-0.48],[0.36,0.34,0.35]),t.ball("chest",[0,0.48,0],[0.33,0.32,0.36],{melt:0.34}),t.ball("chest",[0,0.47,0.2],[0.24,0.23,0.21],{melt:0.1}),t.ball("head",[0,0.97,0.3],[0.45,0.39,0.38],{melt:0.11}),t.ball("head",[0,0.85,0.65],[0.2,0.155,0.23],{melt:0.12}),t.both((n,s)=>{let r=[[0.23*n,1.21,0.27],[0.36*n,1.47,0.25],[0.45*n,1.72,0.23]],a={along:[0.15*n,0,1],by:0.56};t.ball("hips",[0.15*n,0.53,-0.66],0.23,{melt:0.09}),t.swing(`ear${s}`,r,[0.19,0.15,0.065],{parent:"head",bones:1,melt:0.05,stiff:4.6,drag:0.34,flat:a})});for(let{name:n,from:s,x:r,z:a}of rf)t.limb([s,n],[[r*0.95,0.32,a],[r,0.1,a+0.01]],[0.13,0.105],{melt:0.06}),t.ball(n,[r,0.07,a+0.05],[0.115,0.075,0.14],{melt:0.05});let e={parent:"hips",bones:1,melt:0.06,stiff:4,drag:0.3};t.swing("tail",[[0,0.7,-0.82],[0,0.8,-0.93]],[0.1,0.085],e),t.layer("nose","#3a2830",{line:0,shine:!0,keep:!0}),t.ball("head",[0,0.915,0.875],[0.07,0.049,0.045]),t.layer("tongue","#ff7d92",{keep:!0});let i={melt:0.02,flat:{along:[0,0.3,1],by:0.6}};t.limb(["tongue"],[[0,0.79,0.855],[0,0.7,0.885]],[0.05,0.062],i)}static marks(t){t.paint(fn,[0,1.15,0.66],[0.06,0.26,0.24]),t.paint(fn,[0,0.81,0.76],[0.26,0.15,0.22]),t.paint(fn,[0,0.5,0.44],[0.21,0.24,0.14],{fur:[15,0.09]}),t.paint(fn,[0,0.17,-0.2],[0.14,0.11,0.22]),t.paint(fn,[0,0,0.22],[0.6,0.15,0.2]),t.paint(fn,[0,0,-0.5],[0.6,0.15,0.2]),t.paint(fn,[0,0.5,-0.89],[0.27,0.23,0.17]),t.paint(fn,[0,0.82,-0.95],[0.09,0.08,0.09]),t.paint("#ffb9b4",[0.36,1.47,0.36],[0.085,0.2,0.12],{both:!0,turn:[0,0,-0.45]})}extra(t){let{hips:e,chest:i,tongue:n}=this.bone,{shimmy:s,blep:r}=this.now;this.beat+=t*(8+34*s),n.scale.setScalar(vt(0.001,r));let a=tt(this.beat)*s;e.rotation.y+=a,i.rotation.y-=a*0.85,e.rotation.z+=a*0.3,e.position.x+=a*0.16}*trick(){let t=se(-this.x)||1;this.stand=-2.75*t,yield this.hold(0.6,{smile:0.8,heed:0,tail:0.6}),this.set({crouch:0.35,lean:0.08,wag:1.2,tail:1});for(let e=1;e<=5;e++)yield this.hold(0.2,{shimmy:0.08*e});this.set({shimmy:0.06,twist:0.35*t,pupil:1.2,smile:0.5}),yield this.hold(0.75,{headYaw:1.9*t,headPitch:-0.14,headRoll:0.18*t}),yield this.hold(0.14,{shimmy:0,crouch:0.6,headYaw:0,twist:0,headRoll:0}),this.stand=0,this.set({crouch:0,lean:0,lid:1,bend:1,smile:1,open:0.5}),this.jump(0.42,2.75*t),yield()=>!this.air,this.set({blep:1,lid:0,bend:0,open:0.16,smile:0.85}),yield this.hold(0.35,{blush:0.9,headRoll:0.16,crouch:0.25}),this.set({lid:1,bend:1}),this.hearts(2),yield 0.55,this.relax(),yield 0.2}*lob(t,e){t.fly(()=>this.lips(0.02,0.02),e+0.65),this.set({heed:0.5,pupil:1.24,open:0.25,ears:0.9}),yield()=>t.left<0.5,yield this.hold(0.14,{crouch:0.7,headPitch:-0.3}),this.set({crouch:0,open:1.2,gape:0.9,headPitch:-0.42,heed:0}),this.jump(0.5),yield()=>!t.flight,yield*this.snap(t),yield()=>!this.air,yield this.hold(0.12,{crouch:0.35})}}var af="#ffd36b",Fy=[{bone:"head",y:1.82,z:0.04,dy:1,dz:-0.2,r:0.09},{bone:"head",y:1.66,z:-0.24,dy:0.7,dz:-0.72,r:0.095},{bone:"head",y:1.4,z:-0.35,dy:0.15,dz:-1,r:0.09},{bone:"chest",y:0.96,z:-0.27,dy:0.2,dz:-1,r:0.085},{bone:"hips",y:0.7,z:-0.44,dy:0.55,dz:-0.85,r:0.085},{bone:"tail0",y:0.6,z:-0.66,dy:0.95,dz:-0.2,r:0.07}],Oy=[[0.82,0.19,0.37],[0.64,0.23,0.41],[0.46,0.19,0.36]];class oh extends Ct{static parts={spread:[2.4,0.2]};static gait={...Ct.gait,walk:{...Ct.gait.walk,roll:0.11,stride:0.6}};static bones=[["hips",null,[0,0.58,-0.04]],["chest","hips",[0,0.84,0]],["head","chest",[0,1.05,0.08]],...dn([0.24,0.08,0.04],[0.27,0.9,0.2])];static face={from:[0,1.37,0.1],top:2,eyes:{yaw:0.52,pitch:0.08,size:[0.122,0.163],iris:"#b4641f"},mouth:{from:[0,1.21,0.38],pitch:-0.18,width:0.15,wrap:0.31,deep:0.11,smile:0.6,teeth:0.032,toothed:2,jaw:0.28},cheeks:{yaw:0.86,pitch:-0.17,size:0.12,blush:0.6,color:"#ffa8b8"}};effort=0;flap=0;static body(t){t.layer("body","#f2625a"),t.ball("hips",[0,0.58,-0.05],[0.42,0.45,0.41],{taper:-0.1}),t.ball("chest",[0,0.87,0.03],[0.32,0.33,0.3],{melt:0.24}),t.ball("head",[0,1.37,0.1],[0.53,0.46,0.46],{melt:0.13}),t.ball("head",[0,1.21,0.43],[0.32,0.21,0.25],{melt:0.16}),t.both((s,r)=>{let a=`foot${r}`;t.limb(["hips",a],[[0.22*s,0.38,-0.03],[0.25*s,0.12,0.04]],[0.19,0.14],{melt:0.12}),t.ball(a,[0.26*s,0.09,0.11],[0.155,0.095,0.2],{melt:0.07}),t.limb(["chest",`arm${r}`],[[0.27*s,0.91,0.2],[0.37*s,0.76,0.41]],[0.095,0.075],{melt:0.05})});let e=[[0,0.5,-0.32],[0,0.4,-0.68],[0,0.46,-0.96],[0,0.66,-1.1]],i={parent:"hips",bones:4,melt:0.18,stiff:1.7,drag:0.42};t.swing("tail",e,[0.23,0.14,0.09,0.06],i);let n={melt:0.04,flat:{along:[0,0.45,1],by:0.55}};t.layer("tip","#ffc24a",{keep:!0}),t.both((s)=>t.limb(["tail3"],[[0,0.69,-1.12],[0.11*s,0.85,-1.17]],[0.066,0.105],n)),this.horns(t),t.both((s,r)=>this.wing(t,s,`wing${r}`)),this.claws(t)}static horns(t){t.layer("horn","#fff1d6",{keep:!0}),t.both((e)=>{let i=[[0.23*e,1.73,0.06],[0.3*e,1.89,-0.01],[0.34*e,1.98,-0.11]];t.rope(["head"],i,[0.1,0.075,0.042],{melt:0.02})}),t.layer("spike","#ffc24a",{keep:!0});for(let{bone:e,y:i,z:n,dy:s,dz:r,r:a}of Fy){let o=Ht(s,r),l=(h)=>[0,i+s/o*h,n+r/o*h];t.limb([e],[l(-0.04),l(0.12)],[a,0.042],{melt:0.01,flat:{along:[1,0,0],by:0.85}})}}static wing(t,e,i){let n=`${i}0`,s={along:[0,0,1],by:0.45},r=[[0.2*e,0.93,-0.22],[0.5*e,1.09,-0.32],[0.77*e,1.17,-0.34]];t.layer(i,"#ffab45"),t.swing(i,r,[0.08,0.16,0.085],{parent:"chest",bones:1,melt:0.04,stiff:4,drag:0.32,flat:s}),t.ball(n,[0.49*e,0.96,-0.31],[0.12,0.11,0.045],{melt:0.035}),t.ball(n,[0.68*e,1.04,-0.33],[0.11,0.105,0.042],{melt:0.035})}static claws(t){t.layer("claw","#fff1d6",{line:0.6,keep:!0}),t.both((e,i)=>{for(let n of[-0.08,0,0.08])t.ball(`foot${i}`,[0.26*e+n,0.065,0.29-Jt(n)*0.3],[0.036,0.038,0.048],{melt:0.01})})}static marks(t){t.paint(af,[0,0.64,0.34],[0.28,0.45,0.34]),t.paint(af,[0,0.98,0.3],[0.2,0.18,0.22]);for(let[e,i,n]of Oy)t.paint("#f2ac3f",[0,e,n],[i,0.022,0.2]);t.paint("#a52f3a",[0.07,1.3,0.66],[0.022,0.018,0.05],{both:!0})}extra(t){this.effort=Me(this.effort,this.air?1:pt(this.pace/2),7,t),this.flap+=t*(3+17*this.effort)}lead(t){if(!t.name.startsWith("wing"))return super.lead(t);let e=t.name.endsWith("L")?1:-1,{armL:i,armR:n,spread:s}=this.now,r=tt(this.flap)*(0.13+0.55*this.effort);return()=>[0,e*r*0.45,e*(r+s*0.55+(i+n)*0.075)]}flame(t,e,i){this.world.bits.flame(this.lips(0.2,0.02),{heading:this.heading,count:t,strength:e,rise:i})}*trick(){this.stand=0.7,this.set({lean:-0.2,headPitch:-0.3,stretch:0.1,open:0.45,round:0.9,puff:0.3}),yield this.hold(0.5,{smile:0.2,armL:0.6,armR:0.6,spread:0.6,heed:0}),this.set({open:0,round:0,puff:1.4,lid:0.9,bend:-0.2}),yield this.hold(0.45,{angry:0.3,blush:1,armL:0.9,armR:0.9,spread:1}),this.set({lean:0.2,headPitch:0.04,headOut:0.1,stretch:-0.05,puff:0,lid:0,bend:0}),yield this.hold(0.2,{open:0.55,round:1,angry:0.5,spread:-0.2}),this.flame(9,1),yield 0.45,this.set({...this.calm,headPitch:0.14,open:0.15,round:0.8,smile:0}),yield this.hold(0.35,{pupil:0.6,heed:0}),yield*this.hiccup(),yield*this.giggle(),this.relax(),yield 0.2}*hiccup(){for(let t=0;t<2;t++)yield this.hold(0.11,{lid:1}),yield this.hold(0.2,{lid:0});this.set({open:0.7,round:0.9,headPitch:-0.2,armL:0.7,armR:0.7}),this.kick("stretch",2),this.jump(0.14),yield 0.07,this.flame(3,0.7),yield()=>!this.air,yield 0.2}*giggle(){this.set({lid:1,bend:1,round:0,smile:1,open:0.8}),this.set({headPitch:-0.14,armL:0.3,armR:0.3,blush:0.9,wag:1});for(let t=0;t<4;t++)this.kick("stretch",0.8),yield this.hold(0.15,t%2?{headRoll:0.14,open:0.45}:{headRoll:-0.14,open:0.85})}*take(t){yield*this.sniffAt(1),this.set({lean:-0.14,headPitch:-0.2,crouch:0.1,stretch:0.06,puff:1.2}),yield this.hold(0.38,{lid:0.9,bend:-0.2,blush:0.9,armL:0.5,armR:0.5,spread:0.8}),this.set({lean:0.24,headPitch:0.5,headOut:0.06,stretch:-0.04,puff:0}),yield this.hold(0.15,{lid:0,squint:0.4,open:0.6,round:1,spread:-0.1}),this.flame(8,0.8,-1),yield 0.2,t.toast(),yield 0.42,this.set({open:0,round:0,headOut:0,squint:0,armL:0,armR:0}),yield this.hold(0.12,{spread:0,pupil:1.2,smile:0.9}),yield*this.flick(t)}}class _i extends Ct{*take(t){let{stand:e}=this,i=0;yield*this.sniffAt(),yield*this.pick(t,{size:0.6,down:0.02}),this.stand=e*1.05,t.hold(()=>this.lips(0.1-0.24*i,0.01)),this.set({lean:-0.12,crouch:0,headPitch:-0.8,open:0.55}),yield this.hold(0.34,{lid:0.9,bend:-0.2,armL:0.35,armR:0.35});for(let n=1;n<=3;n++){if(this.kick("stretch",1.1),yield this.hold(0.1,{open:1.1,headPitch:-0.98,armL:0.6,armR:0.6}),i=n/3,n===3)t.vanish(()=>this.lips(-0.14,0.01));yield this.hold(0.13,{open:0.3,headPitch:-0.76,armL:0.3,armR:0.3})}this.expression.gulp(0.6,0.09),yield this.hold(0.25,{open:0,headPitch:-0.5}),this.stand=e*0.4,this.relax("armL","armR"),this.kick("stretch",-1.4),yield this.hold(0.3,{headPitch:0.08,crouch:0.25,lid:1,bend:1,smile:1})}*chew(){}*swallow(){}}var By=[-0.6,0,0.6];class lh extends _i{static parts={flutter:[1.8,0],shake:[3.6,0]};static tempo=1.1;static gait={..._i.gait,walk:{..._i.gait.walk,speed:0.85,stride:0.42,lift:0.09,roll:0.19,twist:0.14,bob:0.035},run:{..._i.gait.run,speed:2.3,stride:0.74,lift:0.14,roll:0.14,bob:0.08}};static bow={..._i.bow,ahead:0.82,pose:{crouch:0.8,lean:0.45,headPitch:0.25}};static shadow=0.58;static bones=[["hips",null,[0,0.52,-0.05]],["chest","hips",[0,0.72,0.02]],["head","chest",[0,0.94,0.08]],["jaw","head",[0,1.11,0.48]],...dn([0.2,0.07,0.02],[0.36,0.8,0])];static face={from:[0,1.26,0.12],top:1.75,beak:[0,1.1,0.76],eyes:{yaw:0.52,pitch:0.13,size:[0.112,0.145],iris:"#7a4a22"},cheeks:{yaw:0.82,pitch:-0.17,size:0.11,color:"#ff8550",blush:0.6}};beat=0;static body(t){t.layer("body","#ffdf5e"),t.ball("hips",[0,0.55,-0.07],[0.43,0.39,0.43]),t.ball("chest",[0,0.7,0.04],[0.34,0.32,0.33],{melt:0.24}),t.ball("head",[0,1.26,0.12],[0.48,0.44,0.44],{melt:0.1});let e={parent:"hips",bones:1,melt:0.12,stiff:4,drag:0.35};t.swing("tail",[[0,0.6,-0.42],[0,0.7,-0.56],[0,0.84,-0.64]],[0.17,0.11,0.05],e);let i={parent:"head",bones:2,melt:0.05,stiff:2.6,drag:0.3};t.swing("tuft",[[0,1.64,0.12],[0,1.8,0.1],[0.05,1.93,0.16]],[0.075,0.058,0.036],i);for(let[n,s]of[[1.76,[0.21,1.8,0.13]],[1.75,[-0.2,1.77,0.11]]]){let r=[s[0]>0?0.1:-0.1,n,0.1];t.rope(["tuft0"],[[0,1.64,0.12],r,s],[0.065,0.055,0.036],{melt:0.05})}t.layer("wing","#ffd445"),t.both((n,s)=>{let r=[[0.37*n,0.8,0.02],[0.49*n,0.68,-0.04],[0.53*n,0.57,-0.17]];t.rope([`arm${s}`],r,[0.1,0.125,0.06],{melt:0.05,flat:{along:[1,0.35*n,0],by:0.6}})}),this.legs(t),this.bill(t)}static legs(t){t.layer("foot","#ff962e",{keep:!0}),t.both((e,i)=>{let n=0.2*e,s=`foot${i}`;t.limb(["hips",s],[[n*0.95,0.3,0],[n,0.07,0.02]],[0.07,0.062],{melt:0.04}),t.ball(s,[n,0.06,0.15],[0.12,0.036,0.11],{melt:0.05});for(let r of By){let a=[n+tt(r)*0.19,0.065,0.1+zt(r)*0.16];t.limb([s],[[n,0.07,0.04],a],[0.05,0.043],{melt:0.04})}})}static bill(t){t.layer("bill","#ff9f2c",{shine:!0,keep:!0}),t.ball("head",[0,1.147,0.585],[0.19,0.066,0.165],{melt:0.03}),t.ball("head",[0,1.18,0.53],[0.12,0.075,0.1],{melt:0.06}),t.both((e)=>{t.limb(["head"],[[0.14*e,1.14,0.57],[0.215*e,1.17,0.52]],[0.045,0.036],{melt:0.04})}),t.layer("chin","#f07f1f",{line:0.7,keep:!0}),t.ball("jaw",[0,1.09,0.575],[0.14,0.045,0.13],{melt:0.02})}static marks(t){t.paint("#a8432c",[0,1.085,0.54],[0.12,0.055,0.1]),t.paint("#fff0a8",[0,0.6,0.42],[0.26,0.29,0.26],{fur:[16,0.06]})}extra(t){let{flutter:e}=this.now;this.beat+=t*(10+26*e);let i=tt(this.beat)*0.75*e;this.bone.armL.rotation.z+=i,this.bone.armR.rotation.z-=i}lead(t){let e=super.lead(t);if(!t.name.startsWith("tail"))return e;return(i)=>{let[n,s,r]=e(i);return[n,s+tt(this.time*27)*0.75*this.now.shake,r]}}*trick(){this.stand=0.3,this.set({crouch:0.3,pupil:1.15,smile:0.4,heed:0,angry:0.25}),yield this.hold(0.35,{flutter:0.3,armL:0.35,armR:0.35}),yield this.hold(0.35,{flutter:0.65,crouch:0.45,armL:0.5,armR:0.5}),this.set({flutter:1,armL:0.65,armR:0.65}),yield this.hold(0.35,{crouch:0.6,lid:0.9,bend:-0.2,angry:0.5}),this.set({crouch:0,lid:0,bend:0,angry:0,stretch:0.08}),this.set({pupil:0.62,open:0.7,headPitch:0.4,headRoll:0.14}),this.hover(0.36,1.05),this.kick("stretch",1.3),yield 0.55,yield this.hold(0.45,{headPitch:-0.12,headRoll:-0.1,pupil:1.2,open:0.9,smile:1}),this.set({flutter:0,pupil:0.55,open:0.6,armL:0.9,armR:0.9,smile:0}),yield()=>!this.air,this.set({crouch:0.75,stretch:0,armL:0,armR:0,open:0}),yield this.hold(0.22,{headPitch:0.1,headRoll:0,pupil:1,lid:0.9,bend:-0.3}),yield this.hold(0.4,{shake:1,crouch:0.15,lid:0,bend:0,lean:0.12}),this.set({shake:0,crouch:0,lean:-0.14,stretch:0.06,headPitch:-0.22,armL:0.2,armR:0.2}),this.hearts(2),yield this.hold(0.55,{lid:1,bend:1,smile:1,blush:0.9,open:0.25}),this.relax(),yield 0.2}*savor(t){yield this.hold(0.45,{shake:1,crouch:0.1,lean:0.1,lid:0,bend:0,pupil:1.2}),this.set({shake:0,lean:0}),yield*super.savor(t)}}var hh="#86bd30",of=Re([0.24,0.3],[0.45,-0.06],0.07),lf=[0,3,0],hf=[0.8,3,0],zy=0.7,ky=[-0.65,0,0.65],cf={orbit:0,speed:0,wide:0.62,high:0.22,caught:!1},fa=0.001,Gy=new w(0,0,1),pa=new w,uf=new w;class ch extends Nn{static parts={zap:[7,0.15],fly:[2.4,0]};static gait={...Nn.gait,hop:{long:0.8,high:0.3,pause:0.16},dash:{long:1.35,high:0.42,pause:0.06}};static shadow=0.66;static bones=[["hips",null,[0,0.47,-0.16]],["chest","hips",[0,0.55,0.02]],["head","chest",[0,0.7,0.08]],["tongue","head",lf],["fly","head",hf],...Ce(of)];static face={from:[0,0.93,0.11],top:1.6,eyes:{from:[0.28,1.27,0.14],yaw:0.24,pitch:0.06,size:[0.12,0.14],iris:"#6d5a1e",flat:0.55,roll:-0.06},mouth:{pitch:-0.14,width:0.31,smile:0.62,deep:0.13,wrap:0.48,jaw:0.2},cheeks:{yaw:0.82,pitch:-0.12,size:0.12,color:"#ff8a6a",blush:0.5}};spot=new w;tip=new w;prey=null;lure=cf;static body(t){t.layer("body","#a4d63e"),t.ball("hips",[0,0.49,-0.18],[0.41,0.37,0.39]),t.ball("chest",[0,0.57,0.04],[0.4,0.37,0.34],{melt:0.26}),t.ball("head",[0,0.93,0.11],[0.59,0.4,0.46],{melt:0.14}),t.both((e)=>t.ball("head",[0.28*e,1.27,0.14],0.21,{melt:0.07}));for(let e of of)this.leg(t,e);t.layer("tongue","#ff7096",{shine:!0,keep:!0}),t.limb(["tongue"],[lf,[0,3,0.66]],[0.055,0.055],{melt:0.02}),t.ball("tongue",[0,3,0.68],[0.09,0.07,0.09],{melt:0.04}),t.layer("fly","#3a3346",{line:0.5,keep:!0}).ball("fly",hf,[0.05,0.045,0.062],{melt:0.01}),t.layer("wing","#e8f4ff",{line:0.5,keep:!0}),t.both((e)=>{let i=[0,0.3*e,0.5*e];t.ball("fly",[0.8+0.055*e,3.045,-0.01],[0.055,0.036,0.036],{melt:0.005,turn:i})})}static leg(t,{name:e,side:i,front:n,x:s,z:r}){if(n)t.limb(["chest",e],[[0.24*i,0.52,0.18],[s,0.1,r]],[0.11,0.08],{melt:0.06});else t.ball("hips",[0.37*i,0.37,-0.2],[0.18,0.22,0.31],{melt:0.04,turn:[-0.45,0.25*i,0]}),t.limb(["hips",e],[[0.45*i,0.31,-0.32],[s,0.1,r]],[0.12,0.08],{melt:0.05});t.ball(e,[s,0.06,r+0.06],[0.1,0.055,0.11],{melt:0.05});let{out:a,long:o}=n?{out:0,long:0.17}:{out:0.3*i,long:0.22};for(let l of ky){let h=[s+tt(l+a)*0.19,0.055,r+0.06+zt(l+a)*o];t.limb([e],[[s,0.055,r+0.06],h],[0.042,0.038],{melt:0.025}),t.ball(e,h,0.055,{melt:0.02})}}static marks(t){t.paint("#fff3bd",[0,0.51,0.43],[0.28,0.37,0.32]),t.paint("#6fa82f",[0.07,1.02,0.56],[0.022,0.018,0.06],{both:!0}),t.paint(hh,[0.2,1.03,-0.27],[0.11,0.1,0.12]),t.paint(hh,[-0.12,0.8,-0.43],[0.09,0.09,0.1]),t.paint(hh,[0.5,0.49,-0.26],[0.08,0.08,0.1],{both:!0})}run(t){this.prey=null,super.run(t)}extra(t){let{tongue:e,fly:i}=this.bone,[n,s,r]=this.seats.mouth.map((c,p)=>c-this.clay.at("head")[p]),a=vt(0,this.now.zap),o=this.now.fly,{caught:l}=this.lure;this.lure.orbit+=t*this.lure.speed,this.spot.lerp(this.target([n,s,r]),o<0.01?1:1-ke(-14*t)),e.position.set(n,s,r-0.14+0.1*St(1,a*3)),pa.copy(this.spot).sub(e.position);let h=pa.length(),u=a>0.02?1:fa;e.quaternion.setFromUnitVectors(Gy,pa.divideScalar(h)),e.scale.set(u,u,vt(fa,a*h/zy)),this.tip.copy(e.position).addScaledVector(pa,a*h),i.position.copy(l?this.tip:this.spot);let d=l&&a<0.08?fa:vt(fa,o);i.scale.set(d,d*(1+0.12*tt(this.time*60)),d)}target([,t,e]){let{prey:i}=this,{orbit:n,wide:s,high:r}=this.lure;if(i)return this.bone.head.worldToLocal(uf.set(i.x,i.y,i.z));return uf.set(tt(n)*s,t+r+tt(n*3)*0.05,e+0.12+zt(n)*s*0.75)}*come(t){yield*super.come(t,1.65)}*take(t){this.set({crouch:0.5,headPitch:0.14,lean:0.06,angry:0.25}),yield this.hold(0.42,{smile:0.1,open:0,pupil:1.1,heed:0.4}),this.prey={x:t.x,y:t.y,z:t.z},yield this.hold(0.14,{zap:1,open:0.9,angry:0,pupil:0.75,lean:0.12}),t.hold(()=>this.bone.head.localToWorld(this.tip.clone()),0.9),t.tap(),this.kick("stretch",1.3),yield 0.1,t.want=0.5,yield this.hold(0.19,{zap:0,open:1.25,gape:0.8,lean:-0.04,crouch:0.2,headPitch:-0.06}),yield*this.snap(t),this.prey=null}*trick(){let t=se(-this.x)||1;this.stand=0.55*t,this.lure={orbit:-1.6*t,speed:5.6,wide:0.78,high:0.72,caught:!1},this.watch=()=>this.bone.fly.getWorldPosition(new w),yield this.hold(0.75,{fly:1,pupil:1.2,smile:0.2,heed:1,open:0}),yield this.hold(0.45,{crouch:0.4,headPitch:-0.08,angry:0.3,smile:0}),this.lure={...cf,orbit:0.55*t},yield 0.32,yield this.hold(0.17,{zap:1,open:0.8,lean:-0.06,angry:0,pupil:0.8}),this.lure.caught=!0,this.kick("stretch",1.2),yield 0.05,yield this.hold(0.2,{zap:0}),yield*this.gobble(),this.relax(),yield 0.2}*gobble(){this.watch=null,this.set({fly:0,open:0,lean:0,crouch:0.15,lid:1,bend:-0.2}),yield this.hold(0.45,{puff:0.8,pupil:1,headPitch:-0.14,heed:0,smile:0.3}),this.kick("stretch",-1.6),yield this.hold(0.25,{puff:0,headPitch:0.16,crouch:0.3}),this.hearts(2),yield this.hold(0.7,{headPitch:-0.04,headRoll:0.16,bend:1,smile:1,blush:0.95,crouch:0})}}var uh="#d5f6e8",ma=["neck0","neck1","neck2"],dh=Re([0.23,0.14],[0.25,-0.44]),Hy=[[0.1,1.04,-0.3,0.105],[-0.2,0.98,-0.1,0.075],[-0.22,0.94,-0.48,0.08],[0.32,0.86,-0.36,0.075],[0.3,0.9,-0.03,0.055],[0.04,0.86,-0.66,0.07],[0,1.24,0.21,0.055],[0,1.03,0.15,0.065]];class fh extends Ct{static parts={wave:[1.6,0],headPitch:[1.8,0.2],headYaw:[2,0.15],headRoll:[2,0.2]};static tempo=0.9;static gait={...Ct.gait,walk:{...Ct.gait.walk,speed:0.9,stride:0.6,lift:0.11,roll:0.06,bob:0.025},run:{...Ct.gait.run,stride:1.1,lift:0.16,bob:0.08,lean:0.1}};static bow={ahead:1.79,wait:0.44,pose:{crouch:0.55,lean:0.3,headPitch:0.92,tail:0.8}};static shadow=0.68;static bones=[["hips",null,[0,0.62,-0.24]],["chest","hips",[0,0.66,0.06]],["neck0","chest",[0,0.84,0.24]],["neck1","neck0",[0,1.07,0.33]],["neck2","neck1",[0,1.3,0.36]],["head","neck2",[0,1.52,0.4]],...Ce(dh)];static face={from:[0,1.77,0.48],top:2.12,eyes:{yaw:0.52,pitch:0.06,size:[0.1,0.137],iris:"#1f6f78"},mouth:{from:[0,1.65,0.68],pitch:-0.2,width:0.125,wrap:0.25,deep:0.08,smile:0.65,jaw:0.22},cheeks:{yaw:0.84,pitch:-0.18,size:0.11,blush:0.65,color:"#ff8fa0"}};static body(t){t.layer("body","#62d0c9"),t.ball("hips",[0,0.65,-0.26],[0.42,0.39,0.45]),t.ball("chest",[0,0.66,0.06],[0.37,0.36,0.34],{melt:0.3});let e=[[0,0.64,0.1],[0,0.96,0.3],[0,1.19,0.35],[0,1.41,0.37],[0,1.64,0.43]];t.rope(["chest",...ma,"head"],e,[0.28,0.215,0.19,0.18,0.19],{melt:0.14}),t.ball("head",[0,1.77,0.48],[0.39,0.35,0.35],{melt:0.09}),t.ball("head",[0,1.65,0.75],[0.25,0.17,0.2],{melt:0.12});for(let{name:s,from:r,x:a,z:o}of dh)t.limb([r,s],[[a*0.9,0.52,o],[a,0.13,o]],[0.165,0.14],{melt:0.08}),t.ball(s,[a,0.085,o+0.025],[0.155,0.09,0.165],{melt:0.06});let i=[[0,0.64,-0.6],[0,0.48,-0.95],[0,0.42,-1.25],[0,0.52,-1.5]],n={parent:"hips",bones:4,melt:0.18,stiff:1.6,drag:0.45};t.swing("tail",i,[0.26,0.15,0.085,0.045],n),fs(t,dh,{wide:0.075,ahead:0.17,r:[0.037,0.042,0.037]})}static marks(t){t.paint(uh,[0,0.68,0.45],[0.18,0.34,0.2]),t.paint(uh,[0,1.05,0.52],[0.13,0.52,0.17]),t.paint(uh,[0,1.6,0.84],[0.24,0.13,0.18]),t.paint("#2b7f86",[0.065,1.72,0.93],[0.022,0.018,0.05],{both:!0});for(let[e,i,n,s]of Hy)t.paint("#ffe08a",[e,i,n],s)}get throat(){return["head",...[...ma].reverse(),"chest","hips"].map((t)=>this.clay.at(t))}poseHead(t){super.poseHead(t);let{now:e,gaze:i,bone:n,motion:s}=this,r=vt(0,e.headPitch)*0.72+St(0,e.headPitch)*0.17,a=e.headYaw+i.yaw,o=this.poseNeck(r,a),h=pt(e.headPitch,-0.4,0.5)*0.45+i.pitch*0.8-r*3-t.pitch*0.3-n.chest.rotation.x*0.7,u=e.headRoll-o*0.85-(e.tilt+s.roll)*0.4;n.head.rotation.set(h,a*(1-0.13*ma.length),u,"YXZ")}poseNeck(t,e){let{now:i,time:n,phase:s,bone:r}=this,a=St(1,this.pace),o=i.headRoll*0.08-e*0.035;return ma.map((h,u)=>{let d=s*Kt,c=tt(n*7.2-u*1.7)*i.wave+tt(d-u*0.9)*0.045*a+o,p=t+tt(d*2-u*0.8)*0.03*a;return r[h].rotation.set(p,e*0.13+i.twist*0.1,c),c}).reduce((h,u)=>h+u,0)}*trick(){let t=se(-this.x)||1;this.stand=0.55*t,yield this.hold(0.35,{lid:1,bend:0.6,smile:0.8,headPitch:-0.2,heed:0}),this.stand=0.15*t,yield this.hold(1.5,{wave:0.52}),this.stand=0.05*t,this.set({wave:0,lid:0,bend:0,pupil:1.24,headPitch:0.44}),yield this.hold(0.55,{lean:0.2,crouch:0.2,headOut:0.14,tail:0.8}),yield this.hold(0.45,{headRoll:0.46,open:0.3,blush:0.8}),this.hearts(2),yield this.hold(0.8,{lid:1,bend:1,smile:1,blush:1,open:0.5}),this.relax(),yield 0.2}*take(t){let e=0;yield*this.sniffAt(),yield*this.pick(t),t.hold(()=>this.lips(0.1-0.2*e,0.12-0.1*e)),yield this.hold(0.62,{lean:-0.04,crouch:0,headPitch:-0.55,tail:0});for(let i=1;i<=2;i++)yield this.hold(0.12,{open:1.1,headPitch:-0.75}),e=i/2,this.crumbs(t),yield this.hold(0.14,{open:0.25,headPitch:-0.55});yield*this.snap(t)}*swallow(){this.set({cheekL:0,cheekR:0,headRoll:0,headPitch:-0.45}),yield this.hold(0.3,{lid:1,bend:-0.4,smile:0.3,open:0}),this.expression.gulp(1.15,0.11),yield 0.55,yield this.hold(0.6,{headPitch:0.1,lid:0,pupil:1.15})}}var df=["leg0","leg7"],Vy=[1.25,0.2,0.25],Wy=0.075,Xy=[{far:0.33,high:0.195,size:1},{far:0.46,high:0.075,size:0.82},{far:0.6,high:0.1,size:0.64}],qy=[[0.2,1.44,0.14,0.09],[-0.06,1.52,-0.02,0.07],[0.34,1.34,-0.12,0.06],[-0.3,1.38,0.02,0.08]],Yy=(t)=>{let e=gi/8+t*gi/4;return(i,n)=>[tt(e)*i,n,zt(e)*i]},ff=Array.from({length:8},(t,e)=>({name:`leg${e}`,at:Yy(e)}));class ph extends Li{static parts={grab:[2.4,0.2]};static swim={cruise:0.85,dash:2,push:2.6,turn:5,high:0.34,bob:0.1,beat:0.5,sway:0.03};static bones=[["hips",null,[0,0.52,0]],["head","hips",[0,0.62,0]]];static face={from:[0,0.96,0],top:1.55,eyes:{yaw:0.44,pitch:-0.02,size:[0.115,0.15],iris:"#4a3f8f"},mouth:{pitch:-0.32,width:0.09,smile:0.7,deep:0.08,wrap:0.4,jaw:0.14},cheeks:{yaw:0.78,pitch:-0.2,size:0.1,blush:0.6}};static body(t){t.layer("body","#b094ff"),t.ball("head",[0,1.02,-0.02],[0.53,0.54,0.5]),t.ball("hips",[0,0.56,0],[0.34,0.2,0.32],{melt:0.2});for(let{name:e,at:i}of ff){let n=[i(0.2,0.5),i(0.36,0.28),i(0.5,0.14),i(0.66,0.2)];t.swing(e,n,[0.14,0.12,0.09,0.055],{parent:"hips",melt:0.09,stiff:1.8,drag:0.5})}t.layer("cup","#ffd9ec",{line:0});for(let{name:e,at:i}of ff)Xy.forEach(({far:n,high:s,size:r},a)=>{t.ball(`${e}${a}`,i(n,s),[0.04*r,0.03*r,0.04*r],{melt:0.005})})}static marks(t){for(let[e,i,n,s]of qy)t.paint("#cbb6ff",[e,i,n],s)}constructor(t,e){super(t,e);this.hinges=new Map(this.ropes.map(({name:i,links:n})=>{let{x:s,z:r}=n[0].axis,a=Ht(s,r);return[i,{x:r/a,z:-s/a,shift:Number(i.slice(3))*1.7}]}))}swayAlong(t,e){super.swayAlong(t,e),this.flow(t,{stretch:[Wy*tt(this.beat)*(0.45+this.effort),16],pitch:[pt(0.34*this.pace/e.dash-this.rise*0.03,-0.3,0.4),6]})}lead({name:t}){let{now:e,beat:i,effort:n,time:s}=this,{x:r,z:a,shift:o}=this.hinges.get(t),l=df.includes(t)?e.grab:0;return(h)=>{let u=tt(i-0.9-h*0.7)*(0.1+0.2*n),d=tt(s*1.3+o-h*0.8)*0.09;return[r,0,a,u+d-e.tail*0.2-e.crouch*0.22-l*Vy[h]]}}*take(t){let[e,i]=df.map((n)=>this.ropes.find((s)=>s.name===n).links.at(-1));this.set({crouch:0.75,lean:0.16,headPitch:0.1,pupil:1.2,open:0}),yield this.hold(0.42,{smile:0.7,heed:0.6}),t.hold(()=>new w().addVectors(e.tip,i.tip).multiplyScalar(0.5),0.7),this.watch=null,this.stand*=0.45,yield this.hold(0.6,{grab:1,crouch:0,lean:0,headPitch:0.06,heed:0});for(let n=1;n<=3;n++)yield this.hold(0.17,{open:1,headPitch:0.16,grab:1.14,lid:0,headRoll:n%2?0.06:-0.06}),t.bite(n),this.crumbs(t,4),this.kick("stretch",-0.9),this.set({cheekL:0.3*n,cheekR:0.3*n}),yield this.hold(0.22,{open:0,headPitch:0,grab:0.98,lid:1,bend:1});t.clear(),yield this.hold(0.1,{grab:0,headRoll:0})}*trick(){yield this.hold(0.3,{crouch:0.4,stretch:-0.1,tail:-0.8,squint:0.4}),this.set({crouch:0,stretch:0.08,tail:2.2,open:0.5,smile:1,heed:0}),this.hover(0.6,0.9,2*Kt),yield()=>!this.air,this.set({tail:0.4,dizzy:1.1,pupil:0.6,open:0.25,round:0.8,smile:0.2});for(let t=0;t<6;t++){let e=(t%2?1:-1)*(1-t/9);yield this.hold(0.25,{tilt:0.18*e,headRoll:0.14*e})}yield this.hold(0.7,{...this.calm,lid:1,bend:1,smile:0.9}),this.relax(),yield 0.2}}var pf="#4a5d8f",mf="#ffb52e",ga="#fffaf3",Zy=[-0.55,0,0.55],$y={bob:[0,14],roll:[0,14],pitch:[0,14],twist:[0,14],side:[0,14],stretch:[0,14]},gf=new ae,xf=new ae,Jy=new Xe;class mh extends _i{static parts={slide:[2.4,0],armL:[6,0.3],armR:[6,0.3]};static mood={armL:0.17,armR:0.17};static tempo=0.95;static gait={..._i.gait,walk:{..._i.gait.walk,speed:0.66,stride:0.42,lift:0.08,roll:0.19,twist:0.12,bob:0.025,duty:0.66},run:{..._i.gait.run,speed:2.5,stride:0.82,lift:0.13,roll:0.13,bob:0.07,lean:0.14}};static bones=[["hips",null,[0,0.52,0]],["chest","hips",[0,0.74,0.02]],["head","chest",[0,0.96,0.05]],["jaw","head",[0,1.1,0.42]],...dn([0.21,0.07,0.05],[0.38,0.86,0])];static face={from:[0,1.21,0.06],top:1.66,beak:[0,1.08,0.6],eyes:{yaw:0.42,pitch:0.08,size:[0.115,0.15],iris:"#6b4226"},cheeks:{yaw:0.68,pitch:-0.14,size:0.1,color:"#ff7f98",blush:0.65}};spray=0;static body(t){t.layer("body",pf),t.ball("hips",[0,0.55,-0.01],[0.45,0.45,0.41]),t.ball("chest",[0,0.82,0.02],[0.38,0.36,0.36],{melt:0.3}),t.ball("head",[0,1.22,0.05],[0.49,0.45,0.43],{melt:0.2});let e={parent:"hips",bones:1,melt:0.1,stiff:4.5,drag:0.35};t.swing("tail",[[0,0.32,-0.34],[0,0.26,-0.55]],[0.13,0.055],e),t.layer("flipper",pf),t.both((i,n)=>{let s=[[0.39*i,0.87,0],[0.51*i,0.7,0],[0.55*i,0.49,0]];t.rope([`arm${n}`],s,[0.09,0.12,0.072],{melt:0.05,flat:{along:[1,0.3*i,0],by:0.52}})}),this.legs(t),this.bill(t)}static legs(t){t.layer("foot",mf,{keep:!0}),t.both((e,i)=>{let n=0.21*e,s=`foot${i}`;t.limb(["hips",s],[[n*0.95,0.34,0],[n,0.09,0.05]],[0.085,0.062],{melt:0.04}),t.ball(s,[n,0.068,0.12],[0.11,0.052,0.13],{melt:0.04});for(let r of Zy){let a=[n+tt(r)*0.16,0.061,0.16+zt(r)*0.14];t.limb([s],[[n,0.066,0.12],a],[0.052,0.044],{melt:0.03})}})}static bill(t){let e={melt:0.02,flat:{along:[0,1,0],by:0.76}};t.layer("bill",mf,{keep:!0}),t.limb(["head"],[[0,1.135,0.43],[0,1.115,0.585]],[0.095,0.048],e),t.layer("chin","#f2931d",{line:0.7,keep:!0}),t.limb(["jaw"],[[0,1.078,0.43],[0,1.078,0.545]],[0.07,0.048],e)}static marks(t){t.paint(ga,[0,0.57,0.36],[0.33,0.48,0.34]),t.paint(ga,[0.16,1.26,0.42],[0.2,0.21,0.24],{both:!0}),t.paint(ga,[0,1.13,0.42],[0.26,0.17,0.26]),t.paint(ga,[0,1.02,0.42],[0.13,0.12,0.24]),t.paint("#8a3b3a",[0,1.075,0.45],[0.075,0.04,0.08])}swayAlong(t){if(this.want.slide)this.flow(t,$y);else super.swayAlong(t)}extra(t){let{slide:e}=this.now;if(e>0.01)this.lookAhead(pt(e));if(this.spray-=t,this.spray<=0&&this.skids())this.scatter()}skids(){return this.want.slide&&!this.air&&this.pace>=0.5}scatter(){this.spray=0.09,this.world.bits.dust({x:this.x-tt(this.heading)*0.55,z:this.z},{force:0.3,wide:0.3})}lookAhead(t){let{head:e}=this.bone;this.holder.updateMatrixWorld(!0),e.parent.getWorldQuaternion(xf).invert(),gf.setFromEuler(Jy.set(-0.06,this.heading*0.5,0,"YXZ")),e.quaternion.slerp(xf.multiply(gf),t)}*trick(){let t=se(-this.x)||1;yield this.hold(0.22,{crouch:0.35,lean:-0.08,pupil:1.2,smile:0.8,armL:0.55,armR:0.55,heed:0}),this.set({crouch:0,lean:0.2}),this.go(this.x+t*2.3,{run:!0,face:0.25*t}),yield 0.36;for(let e of this.feet)e.hold([e.side*0.2,0.36,-0.52],1.1);this.set({slide:1,lean:1.36,lift:-0.11,headPitch:-0.16}),this.set({armL:0.6,armR:0.6,open:0.7,smile:1,lid:1,bend:1}),this.jump(0.14),yield()=>!this.goal,yield this.hold(0.2,{open:0.15,lid:0,bend:0}),yield*this.standUp(),this.stand=0,this.set({headRoll:0,headYaw:0}),this.hearts(2),yield*this.cheer(4)}*standUp(){this.letGo(),this.set({slide:0,lean:0,lift:0,headPitch:0,armL:0.25,armR:0.25,open:0}),this.kick("stretch",1.2),yield 0.34,this.set({lid:0.9,bend:-0.2});for(let t=0;t<6;t++){let e=t%2?1:-1;yield this.hold(0.075,{headRoll:0.3*e,headYaw:-0.2*e})}}*cheer(t){this.set({lid:1,bend:1,smile:1,blush:0.95,headPitch:-0.14,crouch:0});for(let e=0;e<t;e++){let i=e%2?1:-1;this.kick("stretch",0.9),yield this.hold(0.12,{armL:0.95,armR:0.95,headRoll:0.1*i,tilt:0.04*i}),yield this.hold(0.13,{armL:0.22,armR:0.22})}this.relax(),yield 0.25}*savor(t){this.stand=0,this.say(t),this.hearts(3),yield*this.cheer(6)}}var ms=[0,0.68,0],_f=46;function Ky(t){let e=1-2*(t+0.5)/_f,i=_e(1-e*e),n=t*Kt*0.382;return[tt(n)*i,e,zt(n)*i]}function jy([t,e,i]){let n=i>0.42&&e>-0.75,s=e<-0.86||i<-0.86,r=Jt(t)>0.82&&Jt(e)<0.4;return n||s||r}class gh extends Li{static parts={full:[3.2,0.5]};static mood={round:1,open:0.42,smile:0.1};static swim={...Li.swim,dash:3.4,push:6.5,sway:0.1};static girth=0.55;static bones=[["hips",null,ms],["head","hips",ms],["spikes","head",ms]];static face={from:ms,top:1.3,eyes:{yaw:0.5,pitch:0.13,size:[0.135,0.165],iris:"#7a5326"},mouth:{pitch:-0.2,width:0.064,smile:0.1,deep:0.13,wrap:0.4,jaw:0.14},cheeks:{yaw:0.82,pitch:-0.14,size:0.11,color:"#ff8a70",blush:0.55}};static body(t){let e=(a)=>({along:[1,0,0],by:a});t.layer("body","#f5c86a"),t.ball("head",ms,[0.52,0.5,0.5]),t.ball("head",[0,0.64,-0.3],[0.27,0.27,0.3],{melt:0.3});let i=[[0,0.66,-0.46],[0,0.68,-0.66],[0,0.7,-0.82]],n={parent:"head",bones:2,melt:0.07,stiff:3.4,drag:0.5,flat:e(0.42)};t.swing("tail",i,[0.12,0.09,0.15],n),t.both((a,o)=>{let l=[[0.45*a,0.56,0.02],[0.6*a,0.54,-0.04],[0.71*a,0.53,-0.12]],h={along:[0.3*a,0.6,0.75],by:0.45};t.swing(`fin${o}`,l,[0.07,0.12,0.09],{parent:"head",bones:1,melt:0.05,stiff:4.5,drag:0.45,flat:h})});let s=[[0,1.06,-0.24],[0,1.13,-0.36],[0,1.09,-0.46]];t.rope(["head"],s,[0.08,0.095,0.08],{melt:0.06,flat:e(0.44)}),t.layer("spike","#fbe2a6",{line:0.8});let r=Array.from({length:_f},(a,o)=>Ky(o)).filter((a)=>!jy(a));for(let[a,o,l]of r){let h=(u)=>[a*0.52*u,ms[1]+o*0.5*u,l*0.5*u];t.limb(["spikes"],[h(0.9),h(1.12)],[0.082,0.035],{melt:0.01})}}static marks(t){t.paint("#fffaf0",[0,0.14,0.2],[0.75,0.42,0.8]),t.paint("#d08f45",[0,1.14,-0.2],[0.56,0.4,0.55],{spots:{scale:6.5,size:0.36,seed:3}}),t.paint("#e0a24b",[0.73,0.53,-0.1],[0.11,0.14,0.14],{both:!0}),t.paint("#e0a24b",[0,0.7,-0.84],[0.2,0.25,0.12])}extra(){let{hips:t,spikes:e}=this.bone,{full:i}=this.now;t.scale.multiplyScalar(1+0.45*i),e.scale.setScalar(0.955+0.135*i)}*trick(){let t=se(-this.x)||1,e=this.x;yield this.hold(0.35,{crouch:0.4,stretch:-0.1,lid:0.7,bend:-0.2,open:0.7,round:1,smile:0,heed:0}),this.set({full:1,cross:1,crouch:0,stretch:0,lid:0,bend:0}),this.kick("stretch",1.2),yield this.hold(0.75,{open:0.45,pupil:0.55,armL:0.9,armR:0.9,blush:0.9}),this.set({full:0,cross:0,dizzy:0.9,open:0.55,armL:0.2,armR:0.2,wag:1.2}),this.effort=1,yield*this.zoom(e+t*1.4,{high:0.5,turns:1,time:0.55}),yield*this.zoom(e-t*0.9,{high:0.3,turns:-1,time:0.45}),this.go(e,{run:!0,face:0.1}),this.effort=1,yield 0.45,yield*this.reel(),this.set({dizzy:0,headRoll:0.12,tilt:0,lid:1,bend:1}),this.hearts(2),yield this.hold(0.45,{smile:1,open:0,round:0,blush:0.95}),this.relax(),yield 0.2}*zoom(t,{high:e,turns:i,time:n}){this.jump(e),this.tumble(i,n),this.go(t,{run:!0}),yield n+0.02}*reel(){this.halt(),this.stand=0,this.set({dizzy:1.2,pupil:0.62,open:0.3,round:0.3,smile:0.5,armL:0,armR:0});for(let t=0;t<6;t++){let e=(t%2?1:-1)*(1-t/8);yield this.hold(0.2,{headRoll:0.26*e,tilt:-0.12*e})}}*swallow(){yield*super.swallow(),this.set({full:1,cross:1,lid:0,bend:0,pupil:0.6,headPitch:0,stretch:0}),this.kick("stretch",1.2),yield this.hold(0.75,{lift:0.25,armL:0.8,armR:0.8,blush:0.95}),yield this.hold(0.1,{open:0.9,round:1,headPitch:-0.12}),this.world.bits.bubble(this.lips(0.12)),yield this.hold(0.45,{full:0,cross:0,pupil:1.2,lift:0,armL:0,armR:0})}}var yf="#4b2925",Xs="#fff0d8",vf="#8f3d2a",bf=Re([0.21,0.18],[0.22,-0.36]),Qy={lean:-0.7,crouch:0.45,headPitch:0.42,tail:0.6},t1=[[0.63,-0.86,0],[0.76,-1.19,0.5],[0.94,-1.38,1]];class xh extends Ct{static gait={...Ct.gait,walk:{...Ct.gait.walk,speed:0.95,stride:0.6,lift:0.13,roll:0.085}};static bow={...Ct.bow,ahead:1.07};static shadow=0.64;static bones=[["hips",null,[0,0.56,-0.3]],["chest","hips",[0,0.6,0.04]],["head","chest",[0,0.84,0.18]],...Ce(bf)];static face={from:[0,1.08,0.26],top:1.7,eyes:{yaw:0.45,pitch:0.02,size:[0.102,0.135],iris:"#6a3826"},mouth:{from:[0,0.96,0.56],pitch:-0.34,width:0.095,cat:1,smile:0.6,wrap:0.2,deep:0.075,jaw:0.1},cheeks:{yaw:0.85,pitch:-0.2,size:0.11,blush:0.45,color:"#ff6f7a"}};static body(t){t.layer("body","#dd7040"),t.ball("hips",[0,0.57,-0.31],[0.35,0.35,0.36]),t.ball("chest",[0,0.56,0.04],[0.33,0.33,0.31],{melt:0.24}),t.ball("head",[0,1.08,0.26],[0.47,0.39,0.38],{melt:0.1}),t.ball("head",[0,0.96,0.6],[0.18,0.13,0.15],{melt:0.09}),t.both((n,s)=>{let r=[[0.31*n,1.34,0.22],[0.43*n,1.52,0.21],[0.52*n,1.66,0.2]],a={along:[0.2*n,0,1],by:0.56};t.ball("head",[0.28*n,0.96,0.33],[0.26,0.19,0.25],{melt:0.12}),t.limb(["head"],[[0.4*n,0.95,0.33],[0.63*n,0.87,0.28]],[0.15,0.045],{melt:0.08}),t.swing(`ear${s}`,r,[0.18,0.14,0.07],{parent:"head",bones:1,melt:0.05,stiff:4,drag:0.34,flat:a})});let e=[[0,0.64,-0.55],[0,0.63,-0.84],[0,0.7,-1.12],[0,0.85,-1.34],[0,1.08,-1.44]],i={parent:"hips",bones:5,melt:0.1,stiff:2.4,drag:0.55};t.swing("tail",e,[0.15,0.215,0.235,0.2,0.11],i),t.layer("leg",yf);for(let{name:n,from:s,x:r,z:a}of bf)t.limb([s,n],[[r*0.94,0.42,a],[r,0.12,a+0.01]],[0.145,0.115],{melt:0.06}),t.ball(n,[r,0.075,a+0.06],[0.125,0.08,0.155],{melt:0.05});t.layer("nose","#2f1c20",{line:0,shine:!0,keep:!0}),t.ball("head",[0,1.005,0.745],[0.057,0.04,0.036])}static marks(t){t.paint(yf,[0,0.24,-0.09],[0.43,0.25,0.64]),t.paint(Xs,[0,0.93,0.7],[0.19,0.13,0.18]),t.paint(Xs,[0.44,0.95,0.54],[0.2,0.14,0.26],{both:!0,turn:[0,0,-0.3],fur:[14,0.08]}),t.paint(Xs,[0.2,1.29,0.6],[0.09,0.055,0.14],{both:!0,turn:[0,0,-0.3]}),t.paint("#a8482a",[0.235,0.945,0.62],[0.036,0.125,0.16],{both:!0,turn:[0,0,0.5]}),t.paint(Xs,[0.44,1.56,0.22],[0.17,0.2,0.24],{both:!0,turn:[0,0,-0.6]}),t.paint(vf,[0.42,1.52,0.31],[0.08,0.12,0.14],{both:!0,turn:[0,0,-0.6]});for(let[e,i,n]of t1)t.paint(Xs,[0,e,i],[0.34,0.34,0.062],{turn:[n,0,0]});t.paint(vf,[0,1.12,-1.46],[0.18,0.13,0.18])}*trick(){let t=se(-this.x)||1;this.stand=0.35*t,yield this.hold(0.35,{crouch:0.6,lean:0.1,angry:0.35,smile:0.1,heed:0}),yield*this.loom(),this.kick("stretch",-2.2),this.set({lean:0.06,crouch:0.5,open:0,round:0,pupil:1}),yield this.hold(0.35,{blush:1,smile:0.15,ears:-0.8,lid:0.35}),this.gaze.dx=-0.2*t,yield this.hold(0.6,{headYaw:-0.8*t,headPitch:0.16,headRoll:-0.12*t}),this.gaze.dx=0,this.set({headYaw:0.05,headPitch:0.1,headRoll:0.2*t}),yield this.hold(0.55,{lid:1,bend:1,smile:0.8,ears:0}),this.relax(),yield 0.2}*loom(){this.set({crouch:0,lean:-0.82,stretch:0.12,headPitch:-0.12,tail:1.5}),this.set({open:1,round:0.35,angry:0.6,smile:0.5,ears:0.8}),this.kick("stretch",1.3);for(let t of this.feet.filter(({front:e})=>e))t.hold([t.side*0.56,1.24,0.22],-1.3);yield 0.8,this.set({angry:0,open:0.45,round:0.8,smile:0,pupil:0.6});for(let t=0;t<5;t++){let e=t%2?1:-1;yield this.hold(0.13,{tilt:0.04*(t+2)*e,side:0.025*t*e})}this.letGo(),yield this.hold(0.22,{tilt:0,side:0,lean:0.24,stretch:0,crouch:0.3,headPitch:0.2,tail:0.2})}*take(t){yield*ca(this,t,Qy)}}var Sf="#fff0c4",e1=[[1.86,0.22,1,0.1,0.12,0.17],[1.8,-0.1,0.9,-0.45,0.13,0.19],[1.54,-0.32,0.45,-0.9,0.13,0.19],[1.16,-0.3,0.3,-1,0.12,0.17],[0.86,-0.52,0.7,-0.8,0.11,0.16],[0.63,-0.76,0.95,-0.35,0.09,0.13],[0.56,-1,1,-0.1,0.07,0.1]],i1=[[0.36,0.93,-0.3,0.085],[0.47,0.7,-0.22,0.065],[0.3,0.6,-0.5,0.075],[0.42,1.62,-0.12,0.08],[0.47,1.44,-0.16,0.055]];class _h extends Ct{static gait={...Ct.gait,walk:{...Ct.gait.walk,roll:0.11,stride:0.66}};static shadow=0.66;static bones=[["hips",null,[0,0.62,-0.05]],["chest","hips",[0,0.9,0.02]],["head","chest",[0,1.1,0.1]],...dn([0.27,0.08,0.04],[0.3,1,0.24])];static face={from:[0,1.42,0.12],top:1.95,eyes:{yaw:0.56,pitch:0.16,size:[0.125,0.165],iris:"#a3622c"},mouth:{from:[0,1.22,0.4],pitch:-0.2,width:0.33,wrap:0.42,deep:0.15,smile:0.42,teeth:0.045,toothed:4,jaw:0.32},cheeks:{yaw:0.86,pitch:-0.12,size:0.12,blush:0.5}};static body(t){t.layer("body","#8fd16a"),t.ball("hips",[0,0.64,-0.06],[0.47,0.5,0.47],{taper:-0.1}),t.ball("chest",[0,0.95,0.08],[0.36,0.36,0.34],{melt:0.24}),t.ball("head",[0,1.42,0.12],[0.55,0.46,0.49],{melt:0.16}),t.ball("head",[0,1.22,0.5],[0.42,0.25,0.36],{melt:0.2}),t.both((n,s)=>{let r=`foot${s}`;t.limb(["hips",r],[[0.24*n,0.42,-0.04],[0.28*n,0.12,0.04]],[0.21,0.15],{melt:0.14}),t.ball(r,[0.29*n,0.09,0.12],[0.17,0.1,0.23],{melt:0.08}),t.limb(["chest",`arm${s}`],[[0.3*n,1,0.24],[0.38*n,0.86,0.46]],[0.09,0.07],{melt:0.06})});let e=[[0,0.52,-0.34],[0,0.4,-0.72],[0,0.4,-1.04],[0,0.54,-1.32]],i={parent:"hips",bones:4,melt:0.2,stiff:1.5,drag:0.45};t.swing("tail",e,[0.36,0.24,0.14,0.05],i),this.spikes(t),this.claws(t)}static spikes(t){t.layer("spike","#ff9d5c");for(let[e,i,n,s,r,a]of e1){let o=Ht(n,s),l=(h)=>[0,e+n/o*h,i+s/o*h];t.limb(null,[l(-0.06),l(a)],[r,0.035],{melt:0.02,flat:{along:[1,0,0],by:0.62}})}}static claws(t){t.layer("claw","#fff3dc",{line:0.6,keep:!0}),t.both((e,i)=>{for(let n of[-0.09,0,0.09])t.ball(`foot${i}`,[0.29*e+n,0.07,0.33-Jt(n)*0.3],[0.036,0.036,0.055],{melt:0.01});for(let n of[-0.035,0.035])t.ball(`arm${i}`,[0.39*e+n,0.835,0.525],[0.024,0.024,0.04],{melt:0.01})})}static marks(t){t.paint(Sf,[0,0.52,0.5],[0.33,0.52,0.42]),t.paint(Sf,[0,1.02,0.62],[0.3,0.12,0.4]),t.paint("#4f9a4c",[0.1,1.39,0.76],[0.028,0.022,0.08],{both:!0});for(let[e,i,n,s]of i1)t.paint("#73ba54",[e,i,n],[s,s*0.85,0.12],{both:!0})}*trick(){this.stand=0.25,this.set({lean:-0.2,headPitch:-0.2,stretch:0.1,puff:0.8}),yield this.hold(0.55,{lid:0.7,bend:-0.2,armL:0.7,armR:0.7,heed:0}),this.set({lean:0.24,headPitch:-0.3,stretch:-0.04,puff:0,lid:0,bend:0,angry:0.5}),this.set({open:1.25,smile:0.4,headOut:0.07,armL:1.1,armR:1.1,tail:1}),this.kick("stretch",1.4),this.say("RAWR");for(let t=0;t<9;t++){let e=t%2?1:-1;yield this.hold(0.075,{headRoll:0.06*e,headYaw:-0.05*e})}this.set({...this.calm,open:0,pupil:1.2,blush:1}),yield this.hold(0.9,{headPitch:0.1,headRoll:0.2,crouch:0.12,smile:0.3}),yield this.hold(0.6,{lid:1,bend:1,smile:0.9}),this.relax(),yield 0.2}*take(t){let e=se(this.stand)||1;yield this.hold(0.3,{lean:0.36,crouch:0.3,headPitch:0.16,heed:0.3,smile:0.4,open:0});for(let i=0;i<6;i++){let n=i%2?{armFront:1,armL:0.05,armR:0.25}:{armFront:0.4,armL:0.25,armR:0.05};yield this.hold(0.085,{...n,lean:0.36+0.02*i,squint:0.4})}this.set({lean:-0.04,crouch:0,armFront:0,armL:0,armR:0,headPitch:-0.04,headYaw:-0.55*e}),yield this.hold(0.55,{squint:0,lid:0.35,bend:-0.2,smile:-0.05,blush:1,heed:0}),this.set({lid:0,bend:0,headYaw:0,blush:0.4}),yield*super.take(t)}}var Mf="#6b93bf",wf={melt:0.07,flat:{along:[1,0,0],by:0.45}};class yh extends Li{static bones=[["hips",null,[0,0.62,-0.12]],["head","hips",[0,0.66,0.1]]];static face={from:[0,0.7,0.2],top:1.4,eyes:{yaw:0.54,pitch:0.24,size:[0.127,0.16],iris:"#2f5d8c"},mouth:{pitch:-0.17,width:0.22,smile:0.8,deep:0.12,wrap:0.36,jaw:0.22,teeth:0.042,toothed:3},cheeks:{yaw:0.86,pitch:-0.06,size:0.1,color:"#ff8f9a",blush:0.45}};static body(t){t.layer("body",Mf),t.ball("head",[0,0.7,0.18],[0.49,0.47,0.47]),t.ball("head",[0,0.72,0.42],[0.33,0.29,0.34],{melt:0.2}),t.ball("hips",[0,0.65,-0.2],[0.36,0.37,0.45],{melt:0.3});let e=[[0,0.65,-0.46],[0,0.65,-0.72],[0,0.66,-0.94],[0,0.68,-1.08]];t.swing("tail",e,[0.23,0.14,0.09,0.08],{parent:"hips",melt:0.14,stiff:3,drag:0.5}),t.rope(["tail2"],[[0,0.68,-1.04],[0,0.88,-1.18],[0,1.08,-1.34]],[0.14,0.12,0.08],wf),t.rope(["tail2"],[[0,0.66,-1.04],[0,0.52,-1.16],[0,0.4,-1.24]],[0.12,0.1,0.08],wf);let i=[[0,0.98,-0.06],[0,1.2,-0.17],[0,1.34,-0.34]];t.rope(["hips"],i,[0.2,0.145,0.085],{melt:0.09,flat:{along:[1,0,0],by:0.42}}),t.layer("flipper",Mf),t.both((n,s)=>{let r=[[0.36*n,0.46,0.08],[0.57*n,0.37,-0.03],[0.73*n,0.33,-0.18]],a={along:[0.3*n,0.9,0.3],by:0.44};t.swing(`fin${s}`,r,[0.11,0.14,0.085],{parent:"head",bones:2,melt:0.07,stiff:4,drag:0.45,flat:a})})}static marks(t){for(let e of[0.07,-0.025,-0.12])t.paint("#3f5d85",[0.45,0.65,e],[0.14,0.085,0.017],{both:!0,turn:[-0.16,0,0]});t.paint("#fffaf4",[0,0.14,0.42],[0.8,0.475,1.05]),t.paint("#33517a",[0.075,0.82,0.76],[0.022,0.016,0.05],{both:!0})}*trick(){let t=se(-this.x)||1;yield*this.sneak(t),this.stand=0.1*t,yield this.hold(0.2,{crouch:1,stretch:-0.1}),this.set({crouch:0,stretch:0.06,lean:-0.16,headPitch:-0.14,squint:0,lid:0}),this.set({open:1.25,round:0,smile:0.5,pupil:0.75,armL:1,armR:1,gape:1}),this.jump(0.34),this.kick("stretch",1.8),yield 0.75,this.set({lean:0.04,stretch:0,headPitch:0.08,headRoll:0.24,open:0.5,gape:0,smile:1}),yield this.hold(0.85,{blush:1,pupil:1.2,armL:0.1,armR:0.1,crouch:0.15}),this.hearts(2),yield this.hold(0.5,{lid:1,bend:1,wag:1}),this.relax(),yield 0.2}*sneak(t){this.set({crouch:0.95,lean:0.08,squint:0.85,lid:0.45,pupil:0.85,smile:0.05,wag:0,heed:0}),this.go(this.x+t*0.6,{face:0.5*t}),this.gaze.dx=0.22*t,yield 0.45,this.gaze.dx=-0.22*t,yield 0.45}*come(t){yield*super.come(t,1.75)}*take(t){let e=se(t.x-this.x)||1;this.set({crouch:0.5,lean:0.06,stretch:-0.1,squint:0.55,angry:0.4,smile:0.1,open:0,pupil:0.9});for(let i=0;i<5;i++)yield this.hold(0.09,i%2?{twist:0.14,side:0.04}:{twist:-0.14,side:-0.04});this.set({twist:0,side:0,stretch:0.08,squint:0,angry:0.2,open:1.25,gape:1}),this.set({crouch:0.95,lean:0.04,heed:0.4,armL:0.5,armR:0.5}),this.effort=1,this.vx=e*1.2,this.go(t.x+e*0.7,{run:!0,z:t.z-0.1,face:e*0.7}),yield()=>e*(t.x-this.lips(0,0).x)<0.42||!this.goal,t.hold(()=>this.lips(0.04,0.02),0.7),yield 0.09,yield*this.snap(t),this.set({crouch:0,armL:0,armR:0,angry:0,smile:1}),yield()=>!this.goal}}var vh="#ffe9ae",bh=Re([0.23,0.2],[0.28,-0.4]),n1=[{bone:"head",z:0.56,y:1.11,lean:0.14,r:0.17},{bone:"chest",z:0.24,y:1.02,lean:-0.06,r:0.22},{bone:"hips",z:-0.07,y:1.13,lean:-0.12,r:0.26},{bone:"hips",z:-0.38,y:1.14,lean:-0.08,r:0.27},{bone:"tail0",z:-0.67,y:0.97,lean:-0.6,r:0.22},{bone:"tail1",z:-0.93,y:0.71,lean:-0.45,r:0.16}],s1=[[0.36,0.92,-0.3,0.075],[0.4,0.72,-0.5,0.055],[0.32,0.86,-0.04,0.05]];class Sh extends Ct{static parts={jelly:[1.6,0]};static gait={...Ct.gait,walk:{...Ct.gait.walk,speed:0.9,stride:0.56,lift:0.1,roll:0.1},run:{...Ct.gait.run,stride:1,lift:0.15,bob:0.1}};static bow={...Ct.bow,ahead:1.25,pose:{crouch:0.55,lean:0.24,headPitch:0.24}};static shadow=0.68;static bones=[["hips",null,[0,0.64,-0.24]],["chest","hips",[0,0.6,0.1]],["head","chest",[0,0.66,0.38]],...Ce(bh)];static face={from:[0,0.79,0.6],top:1.7,eyes:{yaw:0.52,pitch:0.08,size:[0.105,0.14],iris:"#8a5a24"},mouth:{from:[0,0.66,0.82],pitch:-0.2,width:0.13,wrap:0.26,deep:0.085,smile:0.6,jaw:0.24},cheeks:{yaw:0.86,pitch:-0.2,size:0.1,blush:0.5}};static body(t){t.layer("body","#ffc65c"),t.ball("hips",[0,0.71,-0.25],[0.43,0.47,0.47]),t.ball("chest",[0,0.6,0.12],[0.34,0.33,0.33],{melt:0.28}),t.ball("head",[0,0.79,0.6],[0.43,0.38,0.37],{taper:-0.08,melt:0.09}),t.ball("head",[0,0.66,0.88],[0.26,0.17,0.18],{melt:0.12});for(let n of bh)this.leg(t,n);let e=[[0,0.68,-0.62],[0,0.56,-0.96],[0,0.52,-1.24],[0,0.6,-1.46]],i={parent:"hips",bones:4,melt:0.18,stiff:1.9,drag:0.42};t.swing("tail",e,[0.28,0.17,0.11,0.075],i),n1.forEach((n,s)=>this.plate(t,n,s)),t.layer("spike","#fff1d6",{keep:!0}),t.both((n)=>{t.limb(["tail3"],[[0.04*n,0.6,-1.42],[0.25*n,0.82,-1.5]],[0.07,0.036],{melt:0.01}),t.limb(["tail2"],[[0.05*n,0.55,-1.25],[0.29*n,0.73,-1.27]],[0.075,0.036],{melt:0.01})}),fs(t,bh,{wide:0.065,ahead:0.17,r:[0.036,0.04,0.036]})}static leg(t,{name:e,from:i,front:n,x:s,z:r}){let{high:a,radii:o,paw:l}=n?{high:0.42,radii:[0.14,0.12],paw:[0.135,0.09,0.15]}:{high:0.48,radii:[0.19,0.14],paw:[0.155,0.09,0.17]};t.limb([i,e],[[s*0.92,a,r],[s,0.13,r+0.01]],o,{melt:0.09}),t.ball(e,[s,0.085,r+0.03],l,{melt:0.06})}static plate(t,{bone:e,z:i,y:n,lean:s,r},a){let o=`plate${a}`,l=a%2?0.08:-0.08,h=(d)=>[l*(1+d*4),n+zt(s)*d,i+tt(s)*d],u={parent:e,bones:1,melt:0.02,stiff:2.4,drag:0.16,flat:{along:[1,0,0],by:0.52}};t.layer(o,"#3fb6a8"),t.swing(o,[h(-0.05),h(r*0.75),h(r*1.55)],[r*0.7,r*0.9,vt(0.07,r*0.4)],u),t.paint("#86ded0",h(r*0.8),[0.2,r*0.4,r*0.4],{on:o})}static marks(t){t.paint(vh,[0,0.27,-0.08],[0.17,0.13,0.13]),t.paint(vh,[0,0.5,0.47],[0.17,0.21,0.11]),t.paint(vh,[0,0.62,0.98],[0.25,0.14,0.18]),t.paint("#a8682a",[0.065,0.725,1.04],[0.022,0.018,0.05],{both:!0});for(let[e,i,n,s]of s1)t.paint("#ffdd92",[e,i,n],s,{both:!0})}lead(t){if(!t.name.startsWith("plate"))return super.lead(t);let e=Number(t.name.slice(5)),i=0.035+0.05*St(1,this.pace),n=tt(this.time*13-e*0.9)*this.now.jelly;return()=>[0,0,n+tt(this.sway*0.8-e*0.8)*i]}*trick(){let t=se(-this.x)||1;this.stand=0.45*t,yield this.hold(0.45,{wag:1.2,tail:0.6,pupil:1.2,smile:0.9,heed:0}),yield*this.wiggle();let e=this.feet.filter(({side:i})=>i===1);for(let i of e)i.hold([i.rest[0]*1.6,0.46,i.rest[1]],-0.6);this.stand=0.15*t,this.set({jelly:0.25,tilt:0.58,side:-0.22,crouch:0.55,twist:0,headRoll:-0.25,headYaw:0}),yield this.hold(0.6,{lid:0,bend:0,pupil:0.5,open:0.8,round:0.8,smile:0}),this.letGo(),this.set({jelly:0,tilt:0,side:0,crouch:0.55,lean:-0.2,headRoll:0}),this.kick("stretch",-1.4),yield this.hold(0.4,{headPitch:-0.12,round:0,open:0,pupil:1}),this.set({lid:1,bend:1,smile:1,open:0.55,blush:0.95}),yield this.hold(0.75,{headRoll:0.2,lean:-0.1,crouch:0.3}),this.relax(),yield 0.2}*wiggle(){for(let t=0;t<10;t++){let e=(t+1)/10,i=t%2?e:-e,n=e>0.5?1:0;this.set({jelly:0.42*e,open:0.5*e,lid:n,bend:n}),this.set({twist:0.2*i,side:0.09*i,tilt:-0.15*i,headRoll:0.16*i,headYaw:-0.22*i}),yield 0.14-0.04*e}}}var Mh="#fff0cc",wh=Re([0.24,0.16],[0.26,-0.44]),Ef={turn:[-0.28,0,0]},r1=[[0,1.55,0.09,0.09],[0.31,1.46,0.11,0.075],[-0.31,1.46,0.11,0.075],[0.49,1.19,0.19,0.065],[-0.49,1.19,0.19,0.065]],a1=[[0.26,0.86,-0.42,0.075],[0.34,0.7,-0.14,0.055],[0.12,0.92,-0.2,0.05]];class Eh extends Ct{static gait={...Ct.gait,walk:{...Ct.gait.walk,speed:0.9,stride:0.56,lift:0.1,roll:0.09},run:{...Ct.gait.run,stride:1,lift:0.15,bob:0.09}};static bow={...Ct.bow,ahead:1.3};static shadow=0.68;static bones=[["hips",null,[0,0.52,-0.3]],["chest","hips",[0,0.54,0.02]],["head","chest",[0,0.76,0.2]],...Ce(wh)];static face={from:[0,0.99,0.36],top:1.8,eyes:{yaw:0.53,pitch:0.04,size:[0.11,0.145],iris:"#3d5aa8"},mouth:{from:[0,0.82,0.62],pitch:-0.22,width:0.13,wrap:0.27,deep:0.09,smile:0.6,jaw:0.24},cheeks:{yaw:0.88,pitch:-0.2,size:0.11,blush:0.45}};static body(t){t.layer("body","#86abf8"),t.ball("hips",[0,0.55,-0.32],[0.4,0.37,0.41]),t.ball("chest",[0,0.54,0.02],[0.37,0.34,0.33],{melt:0.3}),t.ball("chest",[0,0.54,0.19],[0.22,0.21,0.22],{melt:0.09}),t.ball("head",[0,0.99,0.36],[0.47,0.42,0.41],{taper:-0.08,melt:0.12}),t.ball("head",[0,0.82,0.69],[0.27,0.19,0.2],{melt:0.14});for(let{name:i,from:n,x:s,z:r}of wh)t.limb([n,i],[[s*0.92,0.4,r],[s,0.13,r+0.01]],[0.17,0.135],{melt:0.09}),t.ball(i,[s,0.085,r+0.03],[0.15,0.09,0.165],{melt:0.06});let e={parent:"hips",melt:0.16,stiff:2.2,drag:0.42};t.swing("tail",[[0,0.58,-0.62],[0,0.48,-0.88],[0,0.45,-1.12]],[0.21,0.12,0.05],e),this.frill(t),this.horns(t),fs(t,wh,{wide:0.075,ahead:0.18,r:[0.038,0.042,0.038]})}static frill(t){t.layer("frill","#ff9078"),t.ball("head",[0,1.16,0.12],[0.5,0.49,0.1],{...Ef,melt:0.05});for(let e of[-1.75,-1.17,-0.585,0,0.585,1.17,1.75]){let i=zt(e)*0.46,n=[tt(e)*0.47,1.16+i*0.96,0.12-i*0.28];t.ball("head",n,[0.13,0.14,0.085],{...Ef,melt:0.035})}for(let[e,i,n,s]of r1)t.paint("#ffd36b",[e,i,n],[s,s,0.2],{on:"frill"})}static horns(t){t.layer("horn","#fff1d6",{keep:!0}),t.both((e)=>{let i=[[0.2*e,1.27,0.61],[0.235*e,1.37,0.69],[0.248*e,1.44,0.72]];t.rope(["head"],i,[0.098,0.079,0.056],{melt:0.02})}),t.limb(["head"],[[0,0.945,0.855],[0,1.005,0.905]],[0.056,0.042],{melt:0.02})}static marks(t){t.paint(Mh,[0,0.22,-0.14],[0.16,0.13,0.14]),t.paint(Mh,[0,0.52,0.46],[0.16,0.19,0.11]),t.paint(Mh,[0,0.78,0.84],[0.25,0.155,0.19]),t.paint("#4a63b8",[0.07,0.885,0.88],[0.022,0.018,0.05],{both:!0});for(let[e,i,n,s]of a1)t.paint("#a9c5ff",[e,i,n],s,{both:!0})}*trick(){let t=se(-this.x)||1;this.stand=0.8*t,yield this.hold(0.3,{headPitch:0.16,lean:0.04,angry:0.3,smile:0.2,heed:0}),yield*this.scrape(this.foot(t>0?"footFR":"footFL")),yield this.hold(0.4,{crouch:0.6,lean:0.14,headPitch:0.4,angry:0.5,tail:1.2});let e=this.x+t*1.4;this.set({crouch:0.2}),this.go(e,{run:!0,face:0.55*t}),yield()=>Jt(e-this.x)<0.5,yield*this.brake(),this.stand=0.2*t,this.set({lean:-0.06,crouch:0,headPitch:-0.14,lid:0,bend:0}),this.kick("stretch",1.6),yield this.hold(0.6,{pupil:0.55,open:0.55,round:0.9,smile:0,tail:0}),this.set({...this.calm,lid:1,bend:1,smile:0.95,blush:0.9}),yield this.hold(0.75,{headRoll:0.18,headPitch:-0.08,wag:1.1,heed:0}),this.relax(),yield 0.2}*scrape(t){let[e,i]=t.rest;for(let n=0;n<2;n++)t.hold([e*1.15,0.24,i+0.22],-0.4),yield 0.17,t.hold([e*1.15,0.085,i-0.14],0.4),yield 0.11,this.dust(t),yield 0.09;t.release()}*brake(){let t=this.feet.filter(({front:e})=>e);this.set({lean:-0.2,crouch:0.45,headPitch:0.06,angry:0,lid:0.9,bend:-0.3,open:0.4});for(let e of t)e.hold([e.rest[0]*1.25,0.2,e.rest[1]+0.17],-0.35);for(let e=0;e<3;e++){for(let i of t)this.dust(i);yield 0.11}this.letGo()}dust(t){this.world.bits.dust(t,{force:0.25,wide:0.3})}}var Th={rex:_h,triceratops:Eh,stegosaurus:Sh,longneck:fh,dragon:oh,clownfish:rh,shark:yh,pufferfish:gh,octopus:ph,axolotl:Ql,frog:ch,cat:sh,corgi:ah,bunny:eh,capybara:nh,redpanda:xh,duckling:lh,penguin:mh};var Ah=6,Tf=0.3,o1=`
varying vec2 vAt;
void main() {
  vec4 at = modelMatrix * vec4(position, 1.0);
  vAt = at.xz;
  gl_Position = projectionMatrix * viewMatrix * at;
}`,l1=`
precision highp float;
varying vec2 vAt;
uniform vec4 uBlob[${Ah}];
void main() {
  float clear = 1.0;
  for (int i = 0; i < ${Ah}; i++) {
    vec4 b = uBlob[i];
    if (b.w <= 0.0) continue;
    float d = length((vAt - b.xy) / vec2(b.z, b.z * 0.72)), w = fwidth(d);
    clear = min(clear, 1.0 - b.w * (1.0 - smoothstep(1.0 - w, 1.0 + w, d)));
  }
  float dark = 1.0 - clear;
  gl_FragColor = vec4(vec3(0.05, 0.03, 0.09) * dark, dark);
}`;function h1({bone:t,clay:e,heading:i,constructor:n}){let{elements:s}=t.hips.matrixWorld,r=vt(0,s[13]-e.at("hips")[1]),a=n.shadow*1.12*(0.45+0.55/(1+r*0.9));return[s[12]+tt(i)*0.12,s[14]+zt(i)*0.12,a,Tf]}var c1=({x:t,y:e,z:i,lift:n})=>[t,i,0.3/(1+vt(0,e-n)*0.7),Tf];class Rh extends Ae{constructor(){let t={value:Array.from({length:Ah},()=>new ee)},e={transparent:!0,depthWrite:!1,premultipliedAlpha:!0};super(new Tn(24,8).rotateX(-gi/2),new Oe({...e,uniforms:{uBlob:t},vertexShader:o1,fragmentShader:l1}));this.blobs=t.value,this.renderOrder=-1,this.position.y=0.002,this.frustumCulled=!1}cast({pets:t,things:e}){let i=[...t.map(h1),...e.filter(({held:n})=>!n).map(c1)];this.blobs.forEach((n,s)=>n.set(...i[s]??[0,0,1,0]))}}function u1({bubble:t,things:e}){let i=e.filter(({by:a})=>a).map((a)=>({key:a,kind:"tag",text:a.by,gone:a.taken,at:[a.x,a.y+0.55,a.z]}));if(!t)return i;let{x:n,y:s,z:r}=t.pet.top();return[...i,{key:t,kind:"bubble",text:t.text,gone:t.leaving,at:[n,s+0.26,r]}]}class Ch{constructor(t,e){this.frame=t,this.camera=e,this.shown=new Map,this.spot=new w}sync(t,e,i){let n=u1(t);if(e)n.push({key:"name",kind:"name",text:i,gone:!i,at:[e.x,0,e.z+1.05]});this.tidy(n);for(let s of n)this.pin(s)}tidy(t){for(let[e,i]of this.shown){if(t.some((n)=>n.key===e))continue;i.remove(),this.shown.delete(e)}}element({key:t,kind:e}){if(!this.shown.has(t)){let i=document.createElement("div");i.className=`pet-${e}`,i.append(document.createElement("span")),this.shown.set(t,this.frame.appendChild(i))}return this.shown.get(t)}pin(t){let e=this.element(t),{clientWidth:i,clientHeight:n}=this.frame,{x:s,y:r}=this.spot.set(...t.at).project(this.camera),a=(s+1)/2*i,o=(1-r)/2*n;if(e.firstChild.textContent!==t.text)e.firstChild.textContent=t.text;e.classList.toggle("gone",t.gone),e.style.setProperty("--x",`${a.toFixed(1)}px`),e.style.setProperty("--y",`${o.toFixed(1)}px`)}}var Af=18,d1=[0,3.9,18.4],f1=[0,2.5,0],p1=18.8,m1=1.15,g1=2560,x1=0.05;class Ph{constructor(t,e){this.frame=t,this.world=e,this.pet=null,this.name="",this.request=0,this.last=0,this.renderer=new Cl({alpha:!0,antialias:!0,powerPreference:"low-power"}),this.camera=new Ze(Af,1.7777777777777777,1,60),this.camera.position.set(...d1),this.camera.lookAt(...f1),this.shade=new Rh,this.world.scene.add(this.shade),this.words=new Ch(t,this.camera),t.append(this.renderer.domElement),new ResizeObserver(()=>this.fit()).observe(t),this.fit()}fit(){let{clientWidth:t,clientHeight:e}=this.frame;if(!t||!e)return;this.renderer.setPixelRatio(St(devicePixelRatio,g1/t)),this.renderer.setSize(t,e,!1),this.camera.aspect=t/e,this.camera.updateProjectionMatrix(),this.world.reach=p1*Math.tan(Af*gi/360)*this.camera.aspect-m1}play(){if(this.request)return;this.last=performance.now(),this.request=requestAnimationFrame(this.frameAt)}pause(){cancelAnimationFrame(this.request),this.request=0}frameAt=(t)=>{this.request=requestAnimationFrame(this.frameAt),this.world.tick(pt((t-this.last)/1000,0,x1)),this.last=t,this.draw()};draw(){this.shade.cast(this.world),this.words.sync(this.world,this.pet,this.name),this.renderer.render(this.world.scene,this.camera)}}var _1=["#ff6f8f","#ff8fa6","#ff5577"],y1=["#ff7f6e","#ffd05c","#7fd6c2","#8fb8ff","#ff9ec7","#fff7ec"],v1=[[0,-0.46],[0.26,-0.36],[0.36,-0.12],[0.25,0.18],[0.1,0.42],[0,0.66]],Ih=[0,0,0],b1=["heart","flame","puff","orb"],S1=0.065,Rf=0.04,Cf=0.0001;function M1(t){let e=new Wr(v1.map((i)=>new Ft(...i))).getPoints(22);return{heart:t.get("heart"),puff:t.get("puff"),flame:new Ls(e,20),orb:new ns(0.5,20,14),dot:new ns(0.5,12,8),paper:new on(0.9,0.5,0.05)}}function w1(t,e){let{r:i,g:n,b:s}=new Gt(e),{position:r,normal:a}=t.attributes,o=t.clone(),l=Array.from({length:r.count},()=>[i,n,s,0]).flat();o.setAttribute("aTint",new Ie(new Float32Array(l),4));for(let h of["aLine","aMark","aShade"])o.setAttribute(h,new Ie(new Float32Array(r.count).fill(1),1));return o.setAttribute("aSoft",a)}function E1(t,e){let i=St(1,t/e)-1,n=St(1,(1-t)/0.3);return(1+2.2*i**3+1.2*i**2)*n*n*(3-2*n)}class Pf{constructor(t,{at:e,go:i=Ih,turn:n=Ih,spin:s=Ih,delay:r=0,...a}){Object.assign(this,{size:0.2,life:1,fall:0,drag:0,sway:0,grow:0.14,floor:!1},a,{mesh:t,go:i,spin:s,age:-r,x:e[0],phase:oe()*6}),t.position.set(...e),t.rotation.set(...n),t.scale.setScalar(Cf)}tick(t){if(this.age+=t,this.age<0)return!0;if(this.age>=this.life)return!1;return this.drift(t),this.mesh.rotation.x+=this.spin[0]*t,this.mesh.rotation.y+=this.spin[1]*t,this.mesh.rotation.z+=this.spin[2]*t,this.mesh.scale.setScalar(vt(Cf,this.size*E1(this.age/this.life,this.grow))),!0}drift(t){let{position:e}=this.mesh,i=ke(-this.drag*t),[n,s,r]=this.go;if(this.go=[n*i,s*i-this.fall*t,r*i],this.x+=this.go[0]*t,e.x=this.x+(tt(this.age*3.4+this.phase)-tt(this.phase))*this.sway,e.y+=this.go[1]*t,e.z+=this.go[2]*t,this.floor&&e.y<Rf)this.bounce(e)}bounce(t){let[e,i,n]=this.go;t.y=Rf,this.go=[e*0.5,-i*0.3,n*0.5]}}class Lh{constructor(t,e){this.scene=t,this.forms=M1(e),this.dyed=new Map,this.live=[],this.paint=Nd(),this.edge=hs(this.paint,S1)}form(t,e){let i=t+e;if(!this.dyed.has(i))this.dyed.set(i,w1(this.forms[t],e));return this.dyed.get(i)}add(t,e,i){let n=this.form(t,e),s=new Ae(n,this.paint);if(b1.includes(t))s.add(new Ae(n,this.edge));this.scene.add(s),this.live.push(new Pf(s,i))}tick(t){this.live=this.live.filter((e)=>{let i=e.tick(t);if(!i)this.scene.remove(e.mesh);return i})}hearts({x:t,y:e,z:i},n){for(let s=0;s<n;s++){let r=(s%2?1:-1)*(0.2+0.2*(s%3));this.add("heart",os(_1),{delay:s*0.17,at:[t+r,e+ye(0.05),i+0.35+s*0.09],go:[r*0.3,0.66+oe()*0.24,0],size:0.24+oe()*0.12,life:1.6,sway:0.07,turn:[0,ye(0.3),-r*0.4]})}}crumbs({x:t,y:e,z:i},n,s){for(let r=0;r<s;r++)this.add("dot",os(n),{at:[t+ye(0.1),e-0.02,i+ye(0.08)],go:[ye(1),0.4+oe()*0.8,ye(0.6)+0.3],fall:8,size:0.05+oe()*0.05,life:0.85,floor:!0,grow:0.01})}dust({x:t,z:e},{force:i,wide:n}){for(let s of[-1,1])this.add("puff","#efe6da",{at:[t+s*n,0.07,e+0.1],go:[s*(1.6+oe()*0.8)*(0.5+i),0.3+oe()*0.3,0],drag:4.5,size:0.24*(0.6+i*0.6),life:0.4+oe()*0.08,grow:0.12,turn:[0,s>0?0:gi,0]})}confetti({x:t,z:e}){for(let i=0;i<60;i++)this.add("paper",os(y1),{at:[t+ye(0.2),1.9,e+ye(0.2)],go:[ye(3.6),3+oe()*3,ye(1.2)],fall:5,drag:0.9,size:0.12+oe()*0.07,life:2.2+oe()*0.9,spin:[ye(9),ye(7),ye(9)],sway:0.1,grow:0.04})}smoke({x:t,y:e,z:i}){for(let n=0;n<4;n++)this.add("puff","#8d8790",{delay:0.12+n*0.13,at:[t+ye(0.14),e+0.1,i+ye(0.08)],go:[ye(0.12),0.55+oe()*0.25,0],size:0.17+oe()*0.08,life:0.8,sway:0.07})}bubble({x:t,y:e,z:i}){this.add("orb","#d8f4ff",{at:[t,e,i],go:[0.1,0.5,0.2],size:0.3,life:1.7,sway:0.08,drag:0.3,grow:0.22})}flame({x:t,y:e,z:i},{heading:n,count:s,strength:r,rise:a=0.3}){for(let o=0;o<s;o++){let l=(0.5+1.1*(o/s))*r,h=n+ye(0.2),u=(0.42-0.03*o)*r,d={go:[tt(h)*l,a+oe()*0.25,zt(h)*l],drag:2.4,life:0.75+oe()*0.25,grow:0.18,delay:o*0.045,turn:[0,0,ye(0.2)-tt(n)*0.5]};this.add("flame","#ff7a3c",{...d,at:[t,e,i],size:u}),this.add("flame","#ffd95c",{...d,at:[t,e-u*0.1,i+u*0.32],size:u*0.55})}}}var T1=[[0.02,0.02,0.052],[-0.16,0.08,0.044],[0.15,0.11,0.048],[0.17,-0.09,0.042],[-0.07,-0.15,0.048],[0,0.2,0.042],[-0.2,-0.07,0.036]],A1=[[0.13,0.12,0.13,0.6],[-0.15,0.1,0.12,2.1],[0.02,0.17,0.13,1.2],[-0.07,0.24,0.08,0.2],[0.19,0.07,-0.06,1.8]],R1=[[-0.09,0.07,0.066],[0.1,0.01,0.064],[-0.01,-0.15,0.053]],C1=[[0.02,0.1,0.4],[-0.06,-0.06,1.7],[0.05,-0.23,2.6]];function P1(t){t.layer("body","#e08f42",{shine:!0}).ring(null,[0,0,0],[0.22,0.14],{flat:0.92}),t.paint("#f4b765",[0,0.18,0],[0.33,0.12,0.33]),t.paint("#c4742f",[0,0.05,0],[0.115,0.3,0.115]),t.paint("#c4742f",[0,-0.2,0],[0.42,0.13,0.42]),t.layer("seed","#fff6de",{line:0.45});for(let e=0;e<12;e++){let i=e*2.4,n=0.18+e*7%5*0.024,s=[zt(i)*n,0.134-Jt(n-0.22)*0.5,tt(i)*n];t.ball(null,s,[0.02,0.012,0.036],{turn:[0,e*1.3,0],melt:0.001})}}function I1(t){t.layer("body","#d9964f"),t.ring(null,[0,0,0],[0.21,0.09],{flat:0.82,melt:0.08}),t.ball(null,[0,0,0],[0.25,0.075,0.25],{melt:0.08}),t.paint("#efbb77",[0,0.09,0],[0.25,0.07,0.25]),t.layer("chip","#5e3420",{shine:!0,line:0.6});for(let[e,i,n]of T1)t.ball(null,[e,0.07,i],[n,n*0.62,n],{melt:0.004})}function L1(t){t.layer("body","#ffa9ca",{shine:!0}),t.ring(null,[0,0.03,0],[0.13,0.1],{flat:0.85,melt:0.03}),t.ball(null,[0,0.05,0],[0.16,0.1,0.16],{melt:0.03}),t.ring(null,[0.01,0.14,0],[0.085,0.08],{flat:0.85,melt:0.03}),t.ball(null,[0,0.22,0],[0.085,0.09,0.085],{melt:0.04}),t.layer("cup","#4fb8a8").limb(null,[[0,-0.19,0],[0,-0.03,0]],[0.13,0.17],{melt:0.02}),t.ball(null,[0,-0.36,0],[0.4,0.12,0.4],{cut:!0,melt:0.02}),t.ball(null,[0,0.12,0],[0.5,0.12,0.5],{cut:!0,melt:0.01});for(let e=0;e<8;e++){let i=[tt(e*0.785)*0.16,-0.12,zt(e*0.785)*0.16];t.paint("#a9e4da",i,[0.02,0.2,0.02],{on:"cup"})}t.layer("cherry","#e23746",{shine:!0}).ball(null,[0,0.33,0],0.062),t.layer("sprinkle","#fff3b0",{line:0.4});for(let[e,i,n,s]of A1)t.ball(null,[e,i,n],[0.032,0.013,0.013],{melt:0.001,turn:[0,0,s]})}function N1(t){let e=[-1.3,-0.65,0,0.65,1.3].map((i)=>[tt(i)*0.255,0.015,0.1+zt(i)*0.235]);t.layer("body","#ffcf5e"),t.limb(null,[[0,0,-0.34],[0,0,0.1]],[0.06,0.25],{melt:0.02,flat:{along:[0,1,0],by:0.24}}),t.layer("crust","#d98f45",{shine:!0}),t.rope(null,e,[0.062,0.07,0.072,0.07,0.062],{melt:0.02}),t.layer("salami","#df4f43",{line:0.7});for(let[i,n,s]of R1)t.ball(null,[i,0.045,n],[s,0.022,s],{melt:0.002}),t.paint("#f5877a",[i-0.015,0.07,n+0.012],[s*0.4,0.03,s*0.4],{on:"salami"});t.layer("leaf","#4fa845",{line:0.6});for(let[i,n,s]of C1)t.ball(null,[i,0.054,n],[0.042,0.014,0.022],{melt:0.002,turn:[0,s,0]})}var qs={bagel:{shape:P1,lift:0.13,inside:"#ffe6b8",crumbs:["#e9a660","#d98440","#fff3d6"],bites:[{at:[0.04,0.02,-0.36],r:0.2},{at:[-0.25,0.02,-0.2],r:0.25}]},cookie:{shape:I1,lift:0.075,inside:"#f2cb92",crumbs:["#d99a55","#8a5230","#efbd7e"],bites:[{at:[0.05,0.02,-0.36],r:0.2},{at:[-0.24,0.02,-0.2],r:0.22}]},cupcake:{shape:L1,lift:0.25,upright:!0,inside:"#f6d9a4",crumbs:["#ffb3cf","#fff3f7","#d99a55"],bites:[{at:[0,0.36,0.03],r:0.18},{at:[-0.13,0.17,0.1],r:0.17}]},pizza:{shape:N1,lift:0.07,inside:"#ffe9b0",crumbs:["#ffd166","#e8564a","#e0a058"],bites:[{at:[0,0,-0.42],r:0.21},{at:[0.02,0,-0.18],r:0.2}]}},Ys=[0,1,2];function If(t,e){let{shape:i,bites:n,inside:s}=qs[t],r=n.slice(0,e),a=new Xi;i(a);for(let{name:o,color:l}of a.layers){a.layer(o,l);for(let{at:h,r:u}of r)a.ball(null,h,u,{cut:!0,melt:0.02})}for(let{at:o,r:l}of r)a.paint(s,o,l*1.045);return a}var D1={along:[0,0,1],by:0.6},U1=[[0,0,0.3],[-0.3,-0.08,0.2],[0.31,-0.07,0.22],[0.08,0.17,0.23]];function F1(){let t=new Xi;return t.layer("body","#ff7f6e",{shine:!0}).ball(null,[0,0,0],0.27),t.paint("#fff4e2",[0,0,0],[0.4,0.06,0.4]),t.paint("#ffd05c",[0,0.27,0],0.1),t.paint("#ffd05c",[0,-0.27,0],0.1),t}function O1(){let t=new Xi;return t.both((e)=>{t.limb(null,[[0,-0.4,0],[0.24*e,0.17,0]],[0.07,0.29],{melt:0.03,flat:D1})})}function B1(){let t=new Xi;for(let[e,i,n]of U1)t.ball(null,[e,i,0],[n,n,n*0.7],{melt:0.05});return t}var z1=Object.keys(qs).flatMap((t)=>Ys.map((e)=>[`${t}${e}`,{cell:0.022,sculpt:()=>If(t,e)}])),Lf={ball:{cell:0.04,sculpt:F1},heart:{cell:0.06,sculpt:O1},puff:{cell:0.06,sculpt:B1},...Object.fromEntries(z1)};class Nh{constructor(t){this.shapes=t,this.made=new Map}make(t){let e=this.shapes.get(t),i=aa();return cs(i,Lf[t].sculpt(),e.userData.layers),new Ae(e,i).add(new Ae(e,hs(i)))}take(t){if(!this.made.has(t))this.made.set(t,this.make(t));return this.made.get(t).clone()}}var k1=5.8,G1=0.9,si=new w,H1=new Ut;class Dh{constructor(t,e,{x:i,z:n,lift:s,bounce:r}){this.world=t,this.node=e,this.x=i,this.y=k1,this.z=n,this.vx=0,this.vy=0,this.lift=s,this.bounce=r,this.size=1,this.want=1,this.wobble=0,this.shaken=0,this.touched=!1,this.rest=!1,this.held=null,t.scene.add(e)}shake(t){this.wobble=t,this.shaken=0}fall(t){if(this.vy-=Je*t,this.x+=this.vx*t,this.y+=this.vy*t,this.y>=this.lift)return;this.y=this.lift,this.land(-this.vy),this.rub(t)}land(t){if(this.rest=t<=G1,this.vy=this.rest?0:t*this.bounce,this.rest)return;if(this.shake(St(0.24,t*0.035)),!this.touched)this.world.bits.dust(this,{force:0.35,wide:0.3});this.touched=!0}settle(t){this.shaken+=t,this.size=Me(this.size,this.want,14,t);let e=this.wobble*ke(-7*this.shaken)*tt(30*this.shaken),i=this.size*(1+e);this.node.scale.set(i,this.size*(1-e),i),this.node.position.set(this.x,this.y,this.z)}clear(){this.world.clear(this)}}class Uh extends Dh{constructor(t,e,{x:i,z:n=0,by:s}){let r=qs[e],a=Ys.map((o)=>t.shelf.take(`${e}${o}`));super(t,new fi().add(...a),{x:i,z:n,lift:r.lift,bounce:0.24});this.look=r,this.states=a,this.by=s,this.spin=r.upright?0:2.5,this.face=r.upright?0.12:0.9,this.flight=null,this.grip=0,this.taken=!1,this.show(0)}get left(){return this.flight?this.flight.time-this.flight.t:0}show(t){this.states.forEach((e,i)=>{e.visible=i===t})}bite(t){if(this.show(t),this.size*=1.18,!Ys.includes(t))this.want=0}fly(t,e,{turns:i=1,small:n=0.6}={}){let{x:s,y:r,z:a,node:o}=this;this.held=null,this.flight={from:{x:s,y:r,z:a},to:t,high:e,turns:i,small:n,t:0,time:_e(8*e/Je),roll:o.rotation.x}}hold(t,e=this.want){this.flight=null,this.held=t,this.want=e}vanish(t){this.hold(t,0),this.world.after(0.4,()=>this.clear())}tap(){this.vy=1.5,this.rest=!1,this.shake(0.2)}toast(){for(let t of this.states)t.material=t.material.clone(),t.material.uniforms.uToast.value=1;this.world.bits.smoke(this)}tick(t){if(this.flight)this.soar(this.flight,t);else if(this.held)this.ride(t);else this.drop(t);this.settle(t)}soar(t,e){let{from:i,to:n,high:s,turns:r,small:a,time:o,roll:l}=t;t.t=St(o,t.t+e);let h=t.t/o,u=n();if(this.x=i.x+(u.x-i.x)*h,this.y=i.y+(u.y-i.y)*h+4*s*h*(1-h),this.z=i.z+(u.z-i.z)*h,this.want=1+(a-1)*h,this.node.rotation.x=l+(this.face+r*Kt)*h,h>=1)this.flight=null}ride(t){let{rotation:e}=this.node;this.grip+=t;let i=this.held(),n=1-ke(-(26+500*this.grip)*t);this.x+=(i.x-this.x)*n,this.y+=(i.y-this.y)*n,this.z+=(i.z-this.z)*n,e.x+=(this.face-e.x)*n*0.4,e.y+=(as(e.y/Kt)*Kt-e.y)*n*0.4}drop(t){this.fall(t),this.node.rotation.y+=this.spin*t}rub(){this.spin*=0.35}}class Fh extends Dh{constructor(t,{x:e,z:i=0.2}){let n=t.shelf.take("ball");super(t,new fi().add(n),{x:e,z:i,lift:0.27,bounce:0.66});this.core=n,this.on=null,this.free=0}due(t){let e=this.vy*this.vy+2*Je*(this.y-t);return e>0?vt(0,(this.vy+_e(e))/Je):0}speedTo(t){return _e(2*Je*vt(0.3,t-this.y))}hit(t,e){this.vx=t,this.vy=e,this.rest=!1,this.free=this.world.clock+0.3,this.shake(0.18)}leave(t){this.world.after(t,()=>{this.want=0,this.world.after(0.35,()=>this.clear())})}tick(t){if(this.fall(t),Jt(this.x)>this.world.reach&&this.x*this.vx>0)this.vx*=-0.75;if(this.world.clock>this.free)for(let e of this.world.pets)this.meet(e);this.core.rotation.z-=this.vx*t/this.lift,this.settle(t)}rub(t){this.vx*=ke(-1.1*t)}meet(t){this.nudge(t),this.bump(t)}nudge(t){let e=t.constructor.girth+this.lift,i=this.z-t.z,n=se(this.x-t.x)||1,s=_e(vt(0,e*e-i*i));if(Jt(this.x-t.x)>s||this.y>t.top().y)return;if(this.x=t.x+n*s,(this.vx-t.vx)*n<0)this.vx=t.vx+n*0.6}bump(t){let{matrixWorld:e}=t.bone.head,{y:i,z:n,half:s}=t.skull,[r,a,o]=s.map((c)=>c+this.lift);si.set(this.x,this.y,this.z).applyMatrix4(H1.copy(e).invert());let l=Ht(si.x/r,(si.y-i)/a,(si.z-n)/o);if(l>=1||l<0.01)return;si.set(si.x/(r*r*l),(si.y-i)/(a*a*l),(si.z-n)/(o*o*l));let h=(1-l)/si.length();si.transformDirection(e);let u=Ht(si.x,si.y),d=St(0.12,h/vt(0.2,u));this.rebound(t,{nx:si.x/u,ny:si.y/u,push:d})}rebound(t,{nx:e,ny:i,push:n}){this.x+=e*n,this.y=vt(this.lift,this.y+i*n),this.on=t;let s=(this.vx-t.vx)*e+this.vy*i;if(s>=0)return;if(this.vx-=1.45*s*e,this.vy-=1.45*s*i,this.rest=!1,s<-1.2)this.shake(St(0.2,-s*0.035))}}var V1=0.0125;class Oh{constructor(t){this.scene=new Lr,this.shelf=new Nh(t),this.bits=new Lh(this.scene,t),this.reach=4,this.clock=0,this.pets=[],this.things=[],this.timers=[],this.bubble=null}add(t){return this.pets.push(t),t}remove(t){if(this.pets=this.pets.filter((e)=>e!==t),this.bubble?.pet===t)this.bubble=null;t.dispose()}snack(t,e){return this.drop(new Uh(this,t,e))}ball(t){return this.drop(new Fh(this,t))}drop(t){return this.things.push(t),t}clear(t){this.things=this.things.filter((e)=>e!==t),this.scene.remove(t.node)}interest(){return this.things.at(-1)}say(t,e,i=2.6){let n={pet:t,text:e,leaving:!1};this.bubble=n,this.after(i,()=>{n.leaving=!0,this.after(0.25,()=>this.hush(n))})}hush(t){if(this.bubble===t)this.bubble=null}after(t,e){this.timers.push({at:this.clock+t,done:e})}tick(t){let e=vt(1,od(t/V1));for(let i=0;i<e;i++)this.step(t/e)}step(t){this.clock+=t,this.ring();for(let e of[...this.pets])e.tick(t);for(let e of[...this.things])e.tick(t);this.bits.tick(t)}ring(){let t=this.timers.filter(({at:e})=>e<=this.clock);if(!t.length)return;this.timers=this.timers.filter(({at:e})=>e>this.clock);for(let{done:e}of t)e()}}var W1={own:"",pink:"#ff8fc0",mint:"#5fd0a8",blue:"#6fb4ff",purple:"#a98bff"};class Nf{constructor(t,{frame:e,load:i,...n}){this.load=i,this.world=new Oh(t),this.stage=new Ph(e,this.world),this.director=new Fl(this.world,n),this.models=new Map,this.color="own",this.wish=null,this.shown=null}async dress({animal:t,color:e,name:i}){this.stage.name=i,this.color=e,this.wish=t;let n=await this.model(t);if(this.wish!==t)return;if(this.shown!==t)this.cast(t,n);this.director.pet.dye(W1[this.color])}model(t){if(!this.models.has(t))this.models.set(t,this.hatch(t));return this.models.get(t)}async hatch(t){let e=await Ol(await this.load(t));return Ed(Th[t],e.get(t))}cast(t,e){let i=new Th[t](this.world,e);this.shown=t,this.stage.pet=i,this.director.enter(i)}act(t){this.director.ask(t)}play(){this.stage.play()}pause(){this.stage.pause()}}async function GT({frame:t,load:e,lively:i,instant:n}){let s=await Ol(await e("props"));return new Nf(s,{frame:t,load:e,lively:i,instant:n})}export{GT as openShow};

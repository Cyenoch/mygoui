// Input is the normalized, allowlisted XML emitted by sanitizeDrawing.
const ctx = new OffscreenCanvas(96, 96).getContext('2d', {willReadFrequently: true});
if (!ctx || typeof Path2D !== 'function') throw Error('Canvas unavailable');

function describe(alpha, out) {
  let x0 = 96, y0 = 96, x1 = -1, y1 = -1;
  for (let i = 0; i < 9216; i++) {
    if (alpha[4*i+3] < 128) continue;
    const x = i%96, y = i/96|0;
    x0 = Math.min(x0,x); x1 = Math.max(x1,x);
    y0 = Math.min(y0,y); y1 = Math.max(y1,y);
  }
  if (x1 < 0) return;
  const w = x1-x0+1, h = y1-y0+1, d = Math.max(w,h);
  const sx = 14/Math.max(w,d>>1), sy = 14/Math.max(h,d>>1);
  const mass = new Float64Array(256);
  for (let y=y0; y<=y1; y++) for (let x=x0; x<=x1; x++) {
    const v = alpha[4*(y*96+x)+3]*sx*sy/255;
    if (!v) continue;
    const fx = 7.5+sx*(2*x-x0-x1)/2, fy = 7.5+sy*(2*y-y0-y1)/2;
    const i = (fx|0)+(fy|0)*16, a = fx%1, b = fy%1;
    mass[i] += v*(1-a)*(1-b);
    mass[i+1] += v*a*(1-b);
    mass[i+16] += v*(1-a)*b;
    mass[i+17] += v*a*b;
  }
  for (let i=0; i<256; i++) out[i>>2] |= Math.min(3,Math.round(3*mass[i])) << (i%4*2);
  out[64] = 64*(w-h)/d;
}

function transform(value) {
  for (const [,fn,args] of value.matchAll(/(\w+)\s*\(([^)]*)\)/g)) {
    const [x,y=0,z=0,...rest] = args.trim().split(/[\s,]+/).map(Number);
    switch (fn) {
      case 'translate': ctx.translate(x,y); break;
      case 'scale': ctx.scale(x,/[\s,]/.test(args.trim()) ? y : x); break;
      case 'rotate': ctx.translate(y,z); ctx.rotate(x*Math.PI/180); ctx.translate(-y,-z); break;
      case 'matrix': ctx.transform(x,y,z,...rest); break;
      default: return false;
    }
  }
  return true;
}

function path(tag, a) {
  const p = new Path2D();
  const {cx=0,cy=0,x=0,y=0,rx=0,ry=0} = a;
  switch (tag) {
    case 'path': return new Path2D(a.d);
    case 'circle': p.arc(cx,cy,a.r,0,2*Math.PI); break;
    case 'ellipse': p.ellipse(cx,cy,rx,ry,0,0,2*Math.PI); break;
    case 'rect':
      if (rx || ry) p.roundRect(x,y,a.width,a.height,[{x:+(rx||ry),y:+(ry||rx)}]);
      else p.rect(x,y,a.width,a.height);
      break;
    case 'line': p.moveTo(a.x1||0,a.y1||0); p.lineTo(a.x2||0,a.y2||0); break;
    case 'polyline': case 'polygon': return new Path2D('M'+a.points+(tag==='polygon'?'Z':''));
    default: return null;
  }
  return p;
}

function draw(svg) {
  if (/[%&]|stroke-dash|pathLength|url\(/.test(svg)) return false;
  ctx.resetTransform();
  ctx.clearRect(0,0,96,96);
  const stack = [{fill:'black',stroke:'none'}];
  for (const [,close,tag,attrs] of svg.matchAll(/<(\/?)(\w+)([^>]*)>/g)) {
    if (close) {ctx.restore(); stack.pop(); continue;}
    ctx.save();
    const a = Object.create(stack.at(-1));
    stack.push(a);
    for (const [,k,v] of attrs.matchAll(/([\w-]+)="([^"]*)"/g)) a[k]=v;
    if (Object.hasOwn(a,'transform') && !transform(a.transform)) return false;
    if (tag==='svg') {
      const [x,y,w,h] = a.viewBox.split(' ').map(Number);
      const scale = 96/Math.max(w,h);
      ctx.translate(48,48); ctx.scale(scale,scale); ctx.translate(-x-w/2,-y-h/2);
      continue;
    }
    if (tag==='g') {
      if (a.opacity && +a.opacity!==1) return false;
      continue;
    }
    const p = path(tag,a);
    if (!p) return false;
    if (a.fill!=='none') {
      ctx.fillStyle = a.fill==='currentColor'?'black':a.fill;
      ctx.globalAlpha = (a.opacity??1)*(a['fill-opacity']??1);
      ctx.fill(p,a['fill-rule']||'nonzero');
    }
    if (a.stroke!=='none' && +(a['stroke-width']??1)>0) {
      ctx.strokeStyle = a.stroke==='currentColor'?'black':a.stroke;
      ctx.globalAlpha = (a.opacity??1)*(a['stroke-opacity']??1);
      ctx.lineWidth = a['stroke-width']??1;
      ctx.lineCap = a['stroke-linecap']||'butt';
      ctx.lineJoin = a['stroke-linejoin']||'miter';
      ctx.miterLimit = a['stroke-miterlimit']||4;
      ctx.stroke(p);
    }
  }
  return true;
}

onmessage = ({data}) => {
  const indices = new Uint16Array(data.length/2), fallback = new Uint16Array(indices.length);
  const descriptors = new Uint8Array(indices.length*65);
  let n=0, f=0;
  for (let i=0; i<data.length; i+=2) {
    let ok;
    try { ok = draw(data[i+1]); } catch { ok = false; }
    if (!ok) {
      ctx.canvas.width = 96; // Discard any saved transforms on an early exit.
      fallback[f++] = data[i];
      continue;
    }
    describe(ctx.getImageData(0,0,96,96).data, descriptors.subarray(n*65));
    indices[n++] = data[i];
  }
  postMessage({indices:new Uint8Array(indices.buffer,0,n*2), descriptors:descriptors.subarray(0,n*65),
    fallbackIndices:new Uint8Array(fallback.buffer,0,f*2)}, [indices.buffer,descriptors.buffer,fallback.buffer]);
};

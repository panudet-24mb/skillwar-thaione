/**
 * Hero background · Three.js silk ribbons + sparkles, ported from mockup/index.html `start(THREE)`.
 * Purpose: brand mood on the home hero. Off with prefers-reduced-motion or no WebGL2 (CSS blobs stay).
 * Paused when offscreen or the tab is hidden. Colours come from tokens.css (--gl-1 to --gl-6).
 */
import type * as ThreeNS from "three";

type Three = typeof ThreeNS;

const NOISE = `
  vec3 m289(vec3 x){return x-floor(x*(1.0/289.0))*289.0;} vec4 m289(vec4 x){return x-floor(x*(1.0/289.0))*289.0;}
  vec4 perm(vec4 x){return m289(((x*34.0)+1.0)*x);} vec4 tis(vec4 r){return 1.79284291400159-0.85373472095314*r;}
  float snoise(vec3 v){const vec2 C=vec2(1.0/6.0,1.0/3.0);const vec4 D=vec4(0.0,0.5,1.0,2.0);
    vec3 i=floor(v+dot(v,C.yyy));vec3 x0=v-i+dot(i,C.xxx);vec3 g=step(x0.yzx,x0.xyz);vec3 l=1.0-g;
    vec3 i1=min(g.xyz,l.zxy);vec3 i2=max(g.xyz,l.zxy);vec3 x1=x0-i1+C.xxx;vec3 x2=x0-i2+C.yyy;vec3 x3=x0-D.yyy;i=m289(i);
    vec4 p=perm(perm(perm(i.z+vec4(0.0,i1.z,i2.z,1.0))+i.y+vec4(0.0,i1.y,i2.y,1.0))+i.x+vec4(0.0,i1.x,i2.x,1.0));
    float n_=0.142857142857;vec3 ns=n_*D.wyz-D.xzx;vec4 j=p-49.0*floor(p*ns.z*ns.z);vec4 x_=floor(j*ns.z);vec4 y_=floor(j-7.0*x_);
    vec4 x=x_*ns.x+ns.yyyy;vec4 y=y_*ns.x+ns.yyyy;vec4 h=1.0-abs(x)-abs(y);vec4 b0=vec4(x.xy,y.xy);vec4 b1=vec4(x.zw,y.zw);
    vec4 s0=floor(b0)*2.0+1.0;vec4 s1=floor(b1)*2.0+1.0;vec4 sh=-step(h,vec4(0.0));vec4 a0=b0.xzyw+s0.xzyw*sh.xxyy;vec4 a1=b1.xzyw+s1.xzyw*sh.zzww;
    vec3 p0=vec3(a0.xy,h.x);vec3 p1=vec3(a0.zw,h.y);vec3 p2=vec3(a1.xy,h.z);vec3 p3=vec3(a1.zw,h.w);
    vec4 norm=tis(vec4(dot(p0,p0),dot(p1,p1),dot(p2,p2),dot(p3,p3)));p0*=norm.x;p1*=norm.y;p2*=norm.z;p3*=norm.w;
    vec4 m=max(0.6-vec4(dot(x0,x0),dot(x1,x1),dot(x2,x2),dot(x3,x3)),0.0);m=m*m;
    return 42.0*dot(m*m,vec4(dot(p0,x0),dot(p1,x1),dot(p2,x2),dot(p3,x3)));}`;

const PALETTE = `
  uniform vec3 uC1,uC2,uC3,uC4,uC5,uC6;
  vec3 palette(float k){ float s = fract(k) * 6.0; float f = smoothstep(0.0, 1.0, fract(s));
    if (s < 1.0) return mix(uC1, uC2, f); if (s < 2.0) return mix(uC2, uC3, f); if (s < 3.0) return mix(uC3, uC4, f);
    if (s < 4.0) return mix(uC4, uC5, f); if (s < 5.0) return mix(uC5, uC6, f); return mix(uC6, uC1, f); }`;

const RIBBON_VS = `
  uniform float uTime, uAmp, uTwist, uPhase, uWidth, uLen; uniform vec2 uPointer;
  varying vec2 vUv; varying vec3 vN; varying vec3 vPos;
  ${NOISE}
  vec3 ribbon(vec2 q){
    float x = (q.x - 0.5) * uLen; float t = uTime;
    float y = sin(x * 0.42 + t * 0.32 + uPhase) * uAmp + snoise(vec3(x * 0.16, uPhase, t * 0.1)) * uAmp * 0.55;
    float z = cos(x * 0.3 + t * 0.26 + uPhase * 1.7) * uAmp * 0.9;
    float lift = exp(-pow((x - uPointer.x * uLen * 0.4) * 0.45, 2.0)) * (-uPointer.y) * 0.45;
    float ang = x * uTwist + t * 0.22 + uPhase;
    return vec3(x, y + lift, z) + vec3(0.0, cos(ang), sin(ang)) * (q.y - 0.5) * uWidth;
  }
  void main(){
    vUv = uv;
    vec3 p = ribbon(uv); vec3 px = ribbon(uv + vec2(0.002, 0.0)); vec3 py = ribbon(uv + vec2(0.0, 0.02));
    vN = normalize(normalMatrix * normalize(cross(px - p, py - p)));
    vec4 mv = modelViewMatrix * vec4(p, 1.0); vPos = mv.xyz;
    gl_Position = projectionMatrix * mv;
  }`;

const RIBBON_FS = `
  uniform float uTime, uShift, uAlpha; varying vec2 vUv; varying vec3 vN; varying vec3 vPos;
  ${PALETTE}
  void main(){
    vec3 N = normalize(vN); if (!gl_FrontFacing) N = -N;
    vec3 V = normalize(-vPos); vec3 L = normalize(vec3(0.35, 0.8, 0.55));
    float d = max(dot(N, L), 0.0);
    float spec = pow(max(dot(reflect(-L, N), V), 0.0), 28.0);
    float fres = pow(1.0 - abs(dot(N, V)), 2.4);
    vec3 col = palette(vUv.x * 0.85 + vUv.y * 0.08 + uShift + uTime * 0.015);
    col = mix(col, vec3(1.0), 0.1);
    col = mix(col * 0.86, col, d) + vec3(1.0) * (spec * 0.45 + fres * 0.28);
    float edge = smoothstep(0.0, 0.22, vUv.y) * smoothstep(1.0, 0.78, vUv.y);
    float ends = smoothstep(0.0, 0.14, vUv.x) * smoothstep(1.0, 0.86, vUv.x);
    gl_FragColor = vec4(min(col, vec3(1.0)), uAlpha * edge * ends);
  }`;

/** Each ribbon follows the vertical centre of an element in the hero. */
const RIBBONS = [
  { at: ".composer", dy: -70, z: 0, rot: -0.13, amp: 0.9, width: 1.9, twist: 0.32, phase: 0.0, shift: 0.0, alpha: 0.8 },
  { at: ".chips", dy: 40, z: -1.4, rot: 0.08, amp: 0.7, width: 1.35, twist: 0.46, phase: 2.1, shift: 0.33, alpha: 0.62 },
  { at: "#hero-title", dy: -40, z: -4.5, rot: 0.04, amp: 0.85, width: 2.8, twist: 0.2, phase: 4.2, shift: 0.66, alpha: 0.4 },
];

/** Reads a CSS colour token as linear-ish sRGB floats through a 1px canvas. */
function tokenReader(THREE: Three) {
  const c = document.createElement("canvas");
  c.width = c.height = 1;
  const x = c.getContext("2d", { willReadFrequently: true });
  return (name: string) => {
    if (!x) return new THREE.Vector3(1, 1, 1);
    x.clearRect(0, 0, 1, 1);
    x.fillStyle = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
    x.fillRect(0, 0, 1, 1);
    const d = x.getImageData(0, 0, 1, 1).data;
    return new THREE.Vector3(d[0] / 255, d[1] / 255, d[2] / 255);
  };
}

export function startRibbons(THREE: Three, canvas: HTMLCanvasElement, hero: HTMLElement): () => void {
  const tok = tokenReader(THREE);
  const small = innerWidth < 640;
  const renderer = new THREE.WebGLRenderer({ canvas, antialias: !small, alpha: true, powerPreference: "low-power" });
  const dpr = Math.min(devicePixelRatio || 1, small ? 1.25 : 1.5);
  renderer.setPixelRatio(dpr);
  renderer.setClearColor(0x000000, 0);
  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(35, 1, 0.1, 100);
  camera.position.set(0, 0, 14);

  const shared = {
    uTime: { value: 0 },
    uPointer: { value: new THREE.Vector2() },
    uC1: { value: tok("--gl-1") }, uC2: { value: tok("--gl-2") }, uC3: { value: tok("--gl-3") },
    uC4: { value: tok("--gl-4") }, uC5: { value: tok("--gl-5") }, uC6: { value: tok("--gl-6") },
  };

  const geo = new THREE.PlaneGeometry(1, 1, small ? 160 : 300, small ? 10 : 20);
  const meshes = RIBBONS.map((r) => {
    const m = new THREE.ShaderMaterial({
      vertexShader: RIBBON_VS,
      fragmentShader: RIBBON_FS,
      transparent: true,
      depthWrite: false,
      side: THREE.DoubleSide,
      uniforms: {
        ...shared,
        uAmp: { value: r.amp }, uTwist: { value: r.twist }, uPhase: { value: r.phase }, uWidth: { value: r.width },
        uLen: { value: 14 }, uShift: { value: r.shift }, uAlpha: { value: r.alpha },
      },
    });
    const mesh = new THREE.Mesh(geo, m);
    mesh.frustumCulled = false;
    mesh.rotation.z = r.rot;
    mesh.position.z = r.z;
    scene.add(mesh);
    return { r, mesh, m };
  });

  // sparkles
  const N = small ? 40 : 90;
  const base = new Float32Array(N * 3);
  const seed = new Float32Array(N);
  for (let i = 0; i < N; i++) {
    base[i * 3] = Math.random() - 0.5;
    base[i * 3 + 1] = Math.random() - 0.5;
    base[i * 3 + 2] = Math.random();
    seed[i] = Math.random();
  }
  const pg = new THREE.BufferGeometry();
  pg.setAttribute("position", new THREE.BufferAttribute(base, 3));
  pg.setAttribute("aSeed", new THREE.BufferAttribute(seed, 1));
  const pm = new THREE.ShaderMaterial({
    transparent: true,
    depthWrite: false,
    uniforms: { ...shared, uBox: { value: new THREE.Vector2(10, 8) }, uDpr: { value: dpr } },
    vertexShader: `attribute float aSeed; uniform float uTime, uDpr; uniform vec2 uBox; varying float vSeed;
      void main(){ vSeed = aSeed; float y = fract(position.y + 0.5 + uTime * (0.006 + aSeed * 0.01)) - 0.5;
        vec3 w = vec3(position.x * uBox.x * 1.1 + sin(uTime * 0.3 + aSeed * 12.0) * 0.3, y * uBox.y, -1.0 - position.z * 5.0);
        vec4 mv = modelViewMatrix * vec4(w, 1.0); gl_PointSize = (3.0 + aSeed * 7.0) * uDpr * (14.0 / -mv.z); gl_Position = projectionMatrix * mv; }`,
    fragmentShader: `uniform float uTime; varying float vSeed; ${PALETTE}
      void main(){ float d = length(gl_PointCoord - 0.5); float a = smoothstep(0.5, 0.0, d);
        float tw = 0.55 + 0.45 * sin(uTime * 1.6 + vSeed * 40.0);
        gl_FragColor = vec4(mix(palette(vSeed), vec3(1.0), 0.35), a * tw * 0.75); }`,
  });
  const points = new THREE.Points(pg, pm);
  points.frustumCulled = false;
  scene.add(points);

  let running = false;
  let raf = 0;
  const layout = () => {
    const w = hero.clientWidth;
    const h = hero.clientHeight;
    if (!w || !h) return;
    renderer.setSize(w, h, false);
    const ppu = Math.max(70, Math.min(150, w / 10));
    const visH = h / ppu;
    const visW = w / ppu;
    camera.aspect = w / h;
    camera.fov = (2 * Math.atan(visH / 2 / 14) * 180) / Math.PI;
    camera.updateProjectionMatrix();
    const top = hero.getBoundingClientRect().top;
    meshes.forEach(({ r, mesh, m }) => {
      const el = hero.querySelector(r.at);
      if (!el) return;
      const b = el.getBoundingClientRect();
      const cy = b.top - top + b.height / 2 + r.dy;
      const depth = (14 - r.z) / 14;
      mesh.position.y = (visH / 2 - cy / ppu) * depth;
      m.uniforms.uLen.value = visW * 1.35 * depth;
    });
    pm.uniforms.uBox.value.set(visW, visH);
    if (!running) renderer.render(scene, camera);
  };

  let tx = 0, ty = 0, px = 0, py = 0, t = 0, last = 0, shown = false, visible = true;
  const onPointer = (e: PointerEvent) => {
    tx = (e.clientX / innerWidth) * 2 - 1;
    ty = (e.clientY / innerHeight) * 2 - 1;
  };
  const frame = (now: number) => {
    const dt = Math.min(0.05, (now - last) / 1000 || 0);
    last = now;
    t += dt;
    px += (tx - px) * 0.035;
    py += (ty - py) * 0.035;
    shared.uTime.value = t;
    shared.uPointer.value.set(px, py);
    camera.position.x = px * 0.7;
    camera.position.y = -py * 0.4;
    camera.lookAt(0, 0, 0);
    renderer.render(scene, camera);
    if (!shown) {
      shown = true;
      canvas.classList.add("on");
    }
    raf = running ? requestAnimationFrame(frame) : 0;
  };
  const play = () => {
    if (running || !visible || document.hidden) return;
    running = true;
    last = performance.now();
    raf = requestAnimationFrame(frame);
  };
  const stop = () => {
    running = false;
    cancelAnimationFrame(raf);
    raf = 0;
  };
  const onVisibility = () => (document.hidden ? stop() : play());

  addEventListener("pointermove", onPointer, { passive: true });
  document.addEventListener("visibilitychange", onVisibility);
  const ro = new ResizeObserver(layout);
  ro.observe(hero);
  const io = new IntersectionObserver((es) => {
    visible = es[0].isIntersecting;
    if (visible) play();
    else stop();
  });
  io.observe(hero);
  layout();
  play();

  return () => {
    stop();
    ro.disconnect();
    io.disconnect();
    removeEventListener("pointermove", onPointer);
    document.removeEventListener("visibilitychange", onVisibility);
    geo.dispose();
    pg.dispose();
    pm.dispose();
    meshes.forEach(({ m }) => m.dispose());
    renderer.dispose();
  };
}

export function hasWebGL2(): boolean {
  try {
    return !!document.createElement("canvas").getContext("webgl2");
  } catch {
    return false;
  }
}

export function prefersReducedMotion(): boolean {
  return typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/**
 * น้องวัน · 3D elephant built from primitives (vinyl-toy look), ported from mockup/index.html `startMascot(THREE)`.
 * idle: float, breathe, ear flap, trunk sway, blink · reacts to: pointer (look), hover, happy/wave, think, talk, listen.
 * Reduced motion: static pose, state changes applied at once, renders only on change (NFR7).
 */
import type * as ThreeNS from "three";

type Three = typeof ThreeNS;
export type MascotState = "idle" | "hover-on" | "hover-off" | "happy" | "wave" | "think" | "talk" | "listen";

export interface Mascot {
  setState(state: MascotState): void;
  dispose(): void;
}

function colorReader(THREE: Three) {
  const c = document.createElement("canvas");
  c.width = c.height = 1;
  const x = c.getContext("2d", { willReadFrequently: true });
  return (name: string) => {
    if (!x) return new THREE.Color(0xcccccc);
    x.clearRect(0, 0, 1, 1);
    x.fillStyle = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
    x.fillRect(0, 0, 1, 1);
    const d = x.getImageData(0, 0, 1, 1).data;
    return new THREE.Color().setRGB(d[0] / 255, d[1] / 255, d[2] / 255, THREE.SRGBColorSpace);
  };
}

export function startMascot(THREE: Three, canvas: HTMLCanvasElement, container: HTMLElement): Mascot {
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const px1 = colorReader(THREE);

  const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true, powerPreference: "low-power" });
  renderer.setPixelRatio(Math.min(devicePixelRatio || 1, 2));
  renderer.setClearColor(0x000000, 0);
  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(27, 1, 0.1, 50);
  camera.position.set(0, 0.2, 10);
  camera.lookAt(0, -0.3, 0);
  scene.add(new THREE.HemisphereLight(0xffffff, px1("--pastel-lilac"), 1.5));
  const key = new THREE.DirectionalLight(0xfff3e6, 2.4);
  key.position.set(-3, 4.5, 5);
  scene.add(key);
  const rim = new THREE.DirectionalLight(px1("--gl-1"), 1.6);
  rim.position.set(4, 2.5, -4);
  scene.add(rim);

  const mat = (c: ThreeNS.Color, o: ThreeNS.MeshPhysicalMaterialParameters = {}) =>
    new THREE.MeshPhysicalMaterial({
      color: c, roughness: 0.42, metalness: 0, clearcoat: 0.45, clearcoatRoughness: 0.35, sheen: 0.4, sheenColor: 0xffffff, ...o,
    });
  const skin = mat(px1("--buddy-skin"));
  const skin2 = mat(px1("--buddy-skin-2"));
  const earIn = mat(px1("--buddy-ear"), { roughness: 0.55, clearcoat: 0.2 });
  const cheekM = new THREE.MeshStandardMaterial({ color: px1("--buddy-cheek"), roughness: 0.8, transparent: true, opacity: 0.75 });
  const eyeM = mat(px1("--buddy-eye"), { roughness: 0.12, clearcoat: 1, sheen: 0 });
  const hiM = new THREE.MeshBasicMaterial({ color: 0xffffff });
  const mouthM = new THREE.MeshStandardMaterial({ color: px1("--buddy-mouth"), roughness: 0.6 });
  const SPH = new THREE.SphereGeometry(1, 40, 28);

  const rig = new THREE.Group();
  scene.add(rig);
  const ball = (
    m: ThreeNS.Material, r: number, x: number, y: number, z: number,
    sx = 1, sy = 1, sz = 1, parent: ThreeNS.Object3D = rig,
  ) => {
    const o = new THREE.Mesh(SPH, m);
    o.scale.set(r * sx, r * sy, r * sz);
    o.position.set(x, y, z);
    parent.add(o);
    return o;
  };

  const body = new THREE.Group();
  rig.add(body);
  ball(skin, 0.8, 0, -1.25, 0, 1, 0.9, 0.92, body);
  ball(skin, 0.42, 0, -1.18, 0.5, 1.15, 0.85, 0.6, body); // belly front
  const legGeo = new THREE.CapsuleGeometry(0.2, 0.3, 6, 16);
  [[-0.36, 0.32], [0.36, 0.32], [-0.42, -0.3], [0.42, -0.3]].forEach(([x, z]) => {
    const l = new THREE.Mesh(legGeo, skin2);
    l.position.set(x, -1.86, z);
    body.add(l);
  });
  // rainbow jasmine garland (พวงมาลัย) in brand colours
  const garland = new THREE.Group();
  garland.position.set(0, -0.8, 0.02);
  garland.rotation.x = 0.25;
  rig.add(garland);
  const beadCols = ["--color-card", "--gl-1", "--color-card", "--gl-2", "--color-card", "--gl-3", "--color-card", "--gl-4", "--color-card", "--gl-5", "--color-card", "--gl-6"];
  const beadMs = beadCols.map((c) => mat(px1(c), { roughness: 0.3, clearcoat: 0.8, emissive: px1(c), emissiveIntensity: 0 }));
  const NB = 18;
  for (let i = 0; i < NB; i++) {
    const a = (i / NB) * Math.PI * 2;
    ball(beadMs[i % beadMs.length], 0.09, Math.sin(a) * 0.76, 0, Math.cos(a) * 0.7, 1, 1, 1, garland);
  }
  const pendantM = mat(px1("--marker"), { roughness: 0.25, clearcoat: 1, emissive: px1("--marker"), emissiveIntensity: 0.15 });
  ball(pendantM, 0.13, 0, -0.15, 0.72, 1, 1, 0.8, garland);

  const head = new THREE.Group();
  head.position.set(0, -0.2, 0);
  rig.add(head);
  ball(skin, 1, 0, 0.28, 0, 1.06, 0.95, 0.95, head);
  ball(skin, 0.5, 0, 0.92, -0.05, 1.2, 0.6, 0.9, head); // brow dome
  const ears = [-1, 1].map((sd) => {
    const piv = new THREE.Group();
    piv.position.set(0.9 * sd, 0.38, -0.12);
    head.add(piv);
    const e = ball(skin, 0.64, 0.4 * sd, -0.04, 0, 0.95, 1.12, 0.2, piv);
    e.rotation.y = -0.35 * sd;
    const ei = ball(earIn, 0.47, 0.38 * sd, -0.06, 0.08, 0.88, 1.02, 0.12, piv);
    ei.rotation.y = -0.35 * sd;
    return { piv, sd };
  });
  const eyes = new THREE.Group();
  eyes.position.set(0, 0.38, 0);
  head.add(eyes);
  const eyeL = new THREE.Group();
  const eyeR = new THREE.Group();
  eyeL.position.set(-0.37, 0, 0.86);
  eyeR.position.set(0.37, 0, 0.86);
  eyes.add(eyeL, eyeR);
  [eyeL, eyeR].forEach((g) => {
    ball(eyeM, 0.15, 0, 0, 0, 1, 1.18, 0.6, g);
    ball(hiM, 0.045, 0.05, 0.07, 0.08, 1, 1, 1, g);
    ball(hiM, 0.022, -0.04, -0.05, 0.085, 1, 1, 1, g);
  });
  [-1, 1].forEach((sd) => ball(cheekM, 0.16, 0.6 * sd, 0.06, 0.76, 1, 0.65, 0.3, head));
  const mouth = new THREE.Mesh(new THREE.TorusGeometry(0.12, 0.032, 10, 24, Math.PI), mouthM);
  mouth.position.set(-0.27, -0.24, 0.8);
  mouth.rotation.set(0.2, -0.3, Math.PI);
  head.add(mouth);
  const mouthOpen = ball(mouthM, 0.1, -0.27, -0.27, 0.79, 1, 0.2, 0.5, head);
  // trunk: chain of shrinking spheres along a curl that changes with mood
  const TN = 20;
  const trunk: ThreeNS.Mesh[] = [];
  for (let i = 0; i < TN; i++) trunk.push(ball(skin, 1, 0, 0, 0, 1, 1, 1, head));
  const tipM = ball(skin2, 1, 0, 0, 0, 1, 1, 1, head);
  const layTrunk = (curl: number, sway: number) => {
    let x = 0, y = 0.02, z = 0.93, ph = 0.08 + sway * 0.5;
    for (let i = 0; i < TN; i++) {
      const u = i / (TN - 1);
      const o = trunk[i];
      o.position.set(x, y, z);
      o.scale.setScalar(0.26 - u * 0.135);
      ph += curl * 0.6 * (0.4 + u * 1.2);
      x += Math.sin(ph) * 0.078;
      y -= Math.cos(ph) * 0.078;
      z += 0.015;
    }
    const lst = trunk[TN - 1].position;
    tipM.position.set(lst.x + Math.sin(ph) * 0.06, lst.y - Math.cos(ph) * 0.06, lst.z + 0.01);
    tipM.scale.setScalar(0.115);
  };

  // state
  const S = { mode: "idle" as MascotState, hover: false, modeT: 0, pulse: 0 };
  let tx = 0, ty = 0, blinkAt = 2, blinkT = -1, t = 0, last = performance.now(), raf = 0, shown = false, settle = 0, disposed = false;
  const cur = { yaw: 0, pitch: 0, roll: 0, ear: 0, curl: 0.12, sway: 0, mouth: 0, glow: 0, eyeY: 0 };
  const lerp = (a: number, b: number, k: number) => a + (b - a) * k;

  const frame = (now: number) => {
    if (disposed) return;
    const dt = Math.min(0.05, (now - last) / 1000 || 0);
    last = now;
    if (!reduce) t += dt;
    S.modeT += dt;
    if ((S.mode === "happy" || S.mode === "wave") && S.modeT > 1.5) S.mode = "idle";
    const k = reduce ? 1 : 1 - Math.exp(-dt * 7);
    const m = S.mode;
    let pitch = ty * 0.28, roll = 0, ear = Math.sin(t * 2.3) * 0.07;
    const yaw = tx * 0.55;
    let curl = 0.12 + Math.sin(t * 1.3) * 0.025, sway = Math.sin(t * 0.9) * 0.18, mo = 0, glow = 0, eyeY = 0;
    const flapPhase = t % 4.6;
    if (flapPhase < 0.6) ear += Math.sin((flapPhase / 0.6) * Math.PI * 2) * 0.28;
    if (S.hover) { curl += 0.04; ear += 0.12; }
    if (m === "think") { pitch -= 0.22; roll = 0.16; eyeY = 0.05; curl = 0.08; }
    if (m === "talk") {
      pitch += Math.sin(t * 8) * 0.05; ear += Math.sin(t * 7.5) * 0.12; curl = 0.15 + Math.sin(t * 5.5) * 0.035;
      mo = 0.35 + Math.abs(Math.sin(t * 12.5)) * 0.65; glow = 0.18;
    }
    if (m === "listen") { ear += 0.32; pitch -= 0.06; glow = 0.4 + Math.sin(t * 6) * 0.3; curl = 0.1; }
    if (m === "happy" || m === "wave") { curl = 0.27; sway = Math.sin(t * 9) * 0.45; ear += Math.sin(t * 10) * 0.18; }
    cur.yaw = lerp(cur.yaw, yaw, k); cur.pitch = lerp(cur.pitch, pitch, k); cur.roll = lerp(cur.roll, roll, k); cur.ear = lerp(cur.ear, ear, k);
    cur.curl = lerp(cur.curl, curl, k); cur.sway = lerp(cur.sway, sway, k);
    cur.mouth = lerp(cur.mouth, mo, reduce ? 1 : 1 - Math.exp(-dt * 18));
    cur.glow = lerp(cur.glow, glow, k); cur.eyeY = lerp(cur.eyeY, eyeY, k);

    const bob = reduce ? 0 : Math.sin(t * 1.6) * 0.07;
    S.pulse = Math.max(0, S.pulse - dt / 0.9);
    const hop = reduce ? 0 : Math.sin((1 - S.pulse) * Math.PI) * 0.32 * (S.pulse > 0 ? 1 : 0);
    rig.position.y = bob + hop;
    const squash = reduce ? 0 : S.pulse > 0.82 ? (S.pulse - 0.82) * 0.5 : 0;
    rig.scale.set(1 + squash, 1 - squash, 1 + squash);
    body.scale.y = 1 + (reduce ? 0 : Math.sin(t * 1.6 + 1) * 0.012);
    head.rotation.set(cur.pitch, cur.yaw, cur.roll);
    rig.rotation.y = cur.yaw * 0.25;
    ears.forEach(({ piv, sd }) => { piv.rotation.y = sd * cur.ear; piv.rotation.z = sd * cur.ear * 0.25; });
    eyes.position.y = 0.38 + cur.eyeY;
    if (!reduce) {
      if (t > blinkAt && blinkT < 0) blinkT = 0;
      if (blinkT >= 0) {
        blinkT += dt;
        if (blinkT > 0.16) { blinkT = -1; blinkAt = t + 2 + Math.random() * 3.2; }
      }
    }
    const bl = blinkT >= 0 ? Math.max(0.08, Math.abs(Math.cos((blinkT / 0.16) * Math.PI))) : 1;
    eyeL.scale.y = eyeR.scale.y = bl;
    mouth.visible = cur.mouth < 0.25;
    mouthOpen.visible = !mouth.visible;
    mouthOpen.scale.set(0.1, 0.02 + cur.mouth * 0.07, 0.05);
    layTrunk(cur.curl, cur.sway);
    beadMs.forEach((b) => { b.emissiveIntensity = cur.glow; });
    pendantM.emissiveIntensity = 0.15 + cur.glow;
    renderer.render(scene, camera);
    if (!shown) { shown = true; canvas.classList.add("on"); }
    if (reduce) { settle -= 1; raf = settle > 0 ? requestAnimationFrame(frame) : 0; }
    else raf = document.hidden ? 0 : requestAnimationFrame(frame);
  };
  const kick = () => {
    if (disposed) return;
    if (reduce) {
      settle = 2;
      if (!raf) { last = performance.now(); raf = requestAnimationFrame(frame); }
    } else if (!raf && !document.hidden) {
      last = performance.now();
      raf = requestAnimationFrame(frame);
    }
  };
  const onPointer = (e: PointerEvent) => {
    const r = canvas.getBoundingClientRect();
    const cx = r.left + r.width / 2;
    const cy = r.top + r.height * 0.35;
    tx = Math.max(-1, Math.min(1, (e.clientX - cx) / (innerWidth * 0.5)));
    ty = Math.max(-1, Math.min(1, (e.clientY - cy) / (innerHeight * 0.5)));
    if (reduce) kick();
  };
  const resize = () => {
    const w = container.clientWidth;
    const h = container.clientHeight;
    if (!w || !h) return;
    renderer.setSize(w, h, false);
    camera.aspect = w / h;
    // keep the whole elephant in view on wide or tall stages
    camera.position.z = w / h < 0.9 ? 10 / Math.max(0.55, w / h / 0.9) : 10;
    camera.updateProjectionMatrix();
    kick();
  };
  const onVisibility = () => { if (!document.hidden) kick(); };

  addEventListener("pointermove", onPointer, { passive: true });
  document.addEventListener("visibilitychange", onVisibility);
  const ro = new ResizeObserver(resize);
  ro.observe(container);
  resize();

  return {
    setState(state) {
      if (state === "hover-on") S.hover = true;
      else if (state === "hover-off") S.hover = false;
      else {
        S.mode = state;
        S.modeT = 0;
        if (state === "happy" || state === "wave") S.pulse = 1;
      }
      kick();
    },
    dispose() {
      disposed = true;
      cancelAnimationFrame(raf);
      ro.disconnect();
      removeEventListener("pointermove", onPointer);
      document.removeEventListener("visibilitychange", onVisibility);
      scene.traverse((o) => {
        if (o instanceof THREE.Mesh) (o.material as ThreeNS.Material).dispose();
      });
      SPH.dispose();
      legGeo.dispose();
      renderer.dispose();
    },
  };
}

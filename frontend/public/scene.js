import * as T from "./vendor/three.module.min.js";

export function createPitch(host, onAim) {
  const renderer = new T.WebGLRenderer({
    antialias: true,
    powerPreference: "high-performance",
  });
  renderer.setPixelRatio(Math.min(devicePixelRatio, 1.6));
  renderer.shadowMap.enabled = true;
  renderer.shadowMap.type = T.PCFSoftShadowMap;
  host.append(renderer.domElement);
  const scene = new T.Scene();
  scene.fog = new T.FogExp2(0x344c61, 0.016);
  const camera = new T.PerspectiveCamera(36, 1, 0.05, 140);
  const mats = new Map();
  function material(color) {
    if (!mats.has(color))
      mats.set(
        color,
        new T.MeshStandardMaterial({ color, roughness: 0.85, flatShading: true }),
      );
    return mats.get(color);
  }
  function mesh(geo, color, x, y, z, parent = scene) {
    const obj = new T.Mesh(geo, typeof color === "object" ? color : material(color));
    obj.position.set(x, y, z);
    obj.castShadow = true;
    obj.receiveShadow = true;
    parent.add(obj);
    return obj;
  }
  function group(parent, x, y, z) {
    const obj = new T.Group();
    obj.position.set(x, y, z);
    parent.add(obj);
    return obj;
  }
  function box(w, h, d, c, x, y, z, p) {
    return mesh(new T.BoxGeometry(w, h, d), c, x, y, z, p);
  }
  function tube(rt, rb, h, c, x, y, z, p) {
    return mesh(new T.CylinderGeometry(rt, rb, h, 10), c, x, y, z, p);
  }
  function oval(w, h, d, c, x, y, z, p) {
    const obj = mesh(new T.SphereGeometry(1, 12, 10), c, x, y, z, p);
    obj.scale.set(w, h, d);
    return obj;
  }
  function lines(points, color, opacity = 1) {
    const vertices = points.map((v) => new T.Vector3(...v));
    const obj = new T.LineSegments(
      new T.BufferGeometry().setFromPoints(vertices),
      new T.LineBasicMaterial({ color, transparent: opacity < 1, opacity }),
    );
    scene.add(obj);
    return obj;
  }
  scene.add(new T.HemisphereLight(0xdce9ff, 0x557c45, 1.75));
  const key = new T.DirectionalLight(0xffecc8, 2.8);
  key.position.set(-11, 18, -6);
  key.castShadow = true;
  Object.assign(key.shadow.camera, {
    left: -18,
    right: 18,
    top: 21,
    bottom: -20,
    near: 0.1,
    far: 65,
  });
  key.shadow.mapSize.set(2048, 2048);
  key.shadow.normalBias = 0.015;
  scene.add(key);
  const fill = new T.DirectionalLight(0xadceff, 1.2);
  fill.position.set(6, 7, 12);
  scene.add(fill);
  function texture(w, h, draw) {
    const c = document.createElement("canvas");
    c.width = w;
    c.height = h;
    draw(c.getContext("2d"));
    const t = new T.CanvasTexture(c);
    t.colorSpace = T.SRGBColorSpace;
    return t;
  }
  function buildField() {
    const grass = texture(512, 512, (c) => {
      c.fillStyle = "#45904c";
      c.fillRect(0, 0, 512, 512);
      c.fillStyle = "#397f44";
      c.fillRect(0, 0, 512, 256);
      for (let i = 0; i < 24000; i++) {
        c.fillStyle = i % 2 ? "#ffffff0d" : "#10241119";
        c.fillRect(Math.random() * 512, Math.random() * 512, 1, 2);
      }
    });
    grass.wrapS = grass.wrapT = T.RepeatWrapping;
    grass.repeat.set(8, 7);
    const ground = box(56, 0.24, 75, new T.MeshStandardMaterial({ map: grass }), 0, -0.12, 12);
    ground.castShadow = false;
    const white = 0xe6eee0;
    function paint(x, z, w, d) {
      box(w, 0.012, d, white, x, 0.008, z).castShadow = false;
    }
    paint(0, 0, 51, 0.1);
    for (const [w, d] of [
      [40.32, 16.5],
      [18.32, 5.5],
    ]) {
      paint(0, d, w, 0.09);
      paint(-w / 2, d / 2, 0.09, d);
      paint(w / 2, d / 2, 0.09, d);
    }
    tube(0.11, 0.11, 0.015, white, 0, 0.012, 11);
    const arc = [];
    for (let i = 0; i < 48; i++) {
      for (const n of [i, i + 1]) {
        const a = -0.925 + (1.85 * n) / 48;
        arc.push([Math.sin(a) * 9.15, 0.023, 11 + Math.cos(a) * 9.15]);
      }
    }
    lines(arc, white);
  }

  function buildGoal() {
    const white = 0xe6eee0;
    const net = [];
    for (let i = 0; i <= 37; i++) {
      const x = -3.66 + (7.32 * i) / 37;
      net.push([x, 0, -1.4], [x, 2.44, -0.95], [x, 2.44, -0.95], [x, 2.44, 0]);
    }
    for (let i = 0; i <= 12; i++) {
      const y = (2.44 * i) / 12,
        z = -1.4 + (0.45 * i) / 12;
      net.push(
        [-3.66, y, z],
        [3.66, y, z],
        [-3.66, y, z],
        [-3.66, y, 0],
        [3.66, y, z],
        [3.66, y, 0],
      );
    }
    for (const x of [-3.66, 3.66]) {
      tube(0.055, 0.055, 2.5, white, x, 1.25, 0);
      for (let i = 1; i <= 5; i++)
        net.push([x, 0, (-1.4 * i) / 5], [x, 2.44, (-0.95 * i) / 5]);
    }
    tube(0.055, 0.055, 7.44, white, 0, 2.44, 0).rotation.z = Math.PI / 2;
    for (let i = 1; i <= 5; i++)
      net.push([-3.66, 2.44, (-0.95 * i) / 5], [3.66, 2.44, (-0.95 * i) / 5]);
    lines(net, 0xdfecf3, 0.65);
  }

  function buildStands() {
    const crowd = texture(1024, 256, (c) => {
      c.fillStyle = "#263a49";
      c.fillRect(0, 0, 1024, 256);
      const colors = [
        "#a98c77",
        "#68858c",
        "#a0a9b0",
        "#537e72",
        "#c4b799",
        "#576ab0",
        "#aa655b",
      ];
      for (let j = 0; j < 20; j++) {
        c.fillStyle = "#162b37";
        c.fillRect(0, j * 13, 1024, 3);
        for (let i = 0; i < 134; i++) {
          const x = i * 7.7 + Math.random() * 3,
            y = j * 13 + 2;
          c.fillStyle = colors[Math.floor(Math.random() * colors.length)];
          c.fillRect(x, y + 3, 5, 6);
          c.fillStyle = "#b8a89b";
          c.fillRect(x + 1, y, 2.8, 3);
        }
      }
    });
    crowd.wrapS = T.RepeatWrapping;
    crowd.repeat.x = 9;
    for (let i = 0; i < 2; i++) {
      const tier = mesh(
        new T.CylinderGeometry(33 + i * 7, 29 + i * 7, 3.5, 64, 1, true),
        new T.MeshStandardMaterial({ map: crowd, side: T.DoubleSide }),
        0,
        2.4 + i * 3.9,
        13,
      );
      tier.scale.z = 1.38;
      tier.castShadow = false;
      const lip = mesh(
        new T.CylinderGeometry(33 + i * 7, 33 + i * 7, 0.38, 64, 1, true),
        new T.MeshStandardMaterial({ color: 0x97b1b8, side: T.DoubleSide }),
        0,
        4.2 + i * 3.9,
        13,
      );
      lip.scale.z = 1.38;
      lip.castShadow = false;
    }
    const rim = mesh(
      new T.RingGeometry(35, 42, 72),
      new T.MeshStandardMaterial({ color: 0x273b4d, side: T.DoubleSide }),
      0,
      8.85,
      13,
    );
    rim.rotation.x = Math.PI / 2;
    rim.scale.y = 1.38;
    rim.castShadow = false;
    for (let i = 0; i < 32; i++) {
      const a = (2 * Math.PI * i) / 32;
      tube(0.08, 0.13, 2.4, 0x718493, 37 * Math.cos(a), 8.1, 13 + 51 * Math.sin(a));
    }
    scene.background = texture(16, 256, (c) => {
      const g = c.createLinearGradient(0, 0, 0, 256);
      g.addColorStop(0, "#101d38");
      g.addColorStop(0.52, "#284760");
      g.addColorStop(1, "#78929a");
      c.fillStyle = g;
      c.fillRect(0, 0, 16, 256);
    });
  }

  function buildFloodlights() {
    const glow = texture(128, 128, (c) => {
      const g = c.createRadialGradient(64, 64, 1, 64, 64, 64);
      g.addColorStop(0, "rgba(250,255,255,1)");
      g.addColorStop(0.14, "rgba(203,234,255,.75)");
      g.addColorStop(1, "rgba(171,209,255,0)");
      c.fillStyle = g;
      c.fillRect(0, 0, 128, 128);
    });
    for (const x of [-16, 16, -32, 32]) {
      const z = Math.abs(x) === 16 ? -26 : -9;
      tube(0.13, 0.21, 10.5, 0x586776, x, 5.25, z);
      box(4.4, 1.28, 0.25, 0x263244, x, 10.5, z);
      for (let i = 0; i < 8; i++)
        for (let j = 0; j < 2; j++)
          box(
            0.42,
            0.38,
            0.07,
            new T.MeshBasicMaterial({ color: 0xe9f9ff }),
            x - 1.78 + i * 0.51,
            10.2 + j * 0.55,
            z + 0.19,
          );
      const light = new T.Sprite(
        new T.SpriteMaterial({
          map: glow,
          transparent: true,
          blending: T.AdditiveBlending,
          depthWrite: false,
        }),
      );
      light.position.set(x, 10.5, z + 0.4);
      light.scale.set(10, 6, 1);
      scene.add(light);
    }
  }

  function buildBoards() {
    const ad = texture(1024, 96, (c) => {
      c.fillStyle = "#12232d";
      c.fillRect(0, 0, 1024, 96);
      c.fillStyle = "#bdfa48";
      c.font = "italic bold 60px Arial";
      c.fillText("PENALTY GO", 45, 70);
      c.fillStyle = "#edf5ee";
      c.fillText("PENALTY GO", 560, 70);
    });
    for (let i = -2; i <= 2; i++)
      box(9, 0.83, 0.2, new T.MeshStandardMaterial({ map: ad }), i * 9, 0.47, -4.7);
  }

  buildField();
  buildGoal();
  buildStands();
  buildFloodlights();
  buildBoards();

  function athlete(keeper) {
    const body = group(scene, 0, 0, 0),
      skin = keeper ? 0xc28762 : 0xa96a47,
      jersey = keeper ? 0xf78e21 : 0xf4f6ed,
      shorts = keeper ? 0x352c36 : 0x1b2b35;
    const torso = tube(0.32, 0.23, 0.49, jersey, 0, 1.18, 0, body);
    torso.scale.z = 0.63;
    oval(0.25, 0.15, 0.15, shorts, 0, 0.92, 0, body);
    tube(0.09, 0.1, 0.15, skin, 0, 1.47, 0, body);
    oval(0.146, 0.19, 0.143, skin, 0, 1.66, 0, body);
    oval(0.153, 0.108, 0.146, 0x2d251f, 0, 1.765, 0.008, body);
    tube(0.122, 0.144, 0.045, shorts, 0, 1.432, 0, body);
    oval(0.145, 0.105, 0.11, 0x30251e, 0, 1.72, 0.058, body);
    for (const side of [-1, 1]) {
      oval(0.032, 0.049, 0.032, skin, side * 0.14, 1.66, 0, body);
      oval(0.017, 0.012, 0.014, 0x302621, side * 0.053, 1.68, -0.131, body);
      box(0.043, 0.33, 0.022, keeper ? 0x483a30 : 0x344c47, side * 0.211, 1.16, 0.116, body);
    }
    const legs = [],
      arms = [],
      hands = [];
    for (const side of [-1, 1]) {
      const arm = group(body, side * 0.267, 1.36, 0);
      arm.rotation.z = side * 0.19;
      tube(0.1, 0.092, 0.23, jersey, 0, -0.06, 0, arm);
      tube(0.076, 0.056, 0.27, skin, 0, -0.29, -0.012, arm);
      tube(0.094, 0.091, 0.045, shorts, 0, -0.153, 0, arm);
      hands.push(
        oval(
          keeper ? 0.08 : 0.059,
          0.09,
          0.062,
          keeper ? 0xbdff47 : skin,
          0,
          -0.445,
          -0.022,
          arm,
        ),
      );
      arms.push(arm);
      const hip = group(body, side * 0.132, 0.92, 0);
      tube(0.137, 0.11, 0.27, shorts, 0, -0.11, 0, hip);
      tube(0.105, 0.081, 0.19, skin, 0, -0.31, 0, hip);
      const knee = group(hip, 0, -0.405, 0);
      tube(0.082, 0.055, 0.38, jersey, 0, -0.17, 0, knee);
      tube(0.084, 0.083, 0.045, shorts, 0, -0.037, 0, knee);
      const boot = oval(
        0.086,
        0.072,
        0.16,
        keeper ? 0x263038 : 0xb6ed37,
        0,
        -0.404,
        -0.06,
        knee,
      );
      legs.push({ hip, knee, boot });
    }
    const number = texture(128, 128, (c) => {
      c.fillStyle = "#13262f";
      c.font = "bold 92px Arial";
      c.textAlign = "center";
      c.fillText(keeper ? "1" : "10", 64, 99);
    });
    mesh(
      new T.PlaneGeometry(0.31, 0.3),
      new T.MeshBasicMaterial({ map: number, transparent: true, depthWrite: false }),
      0,
      1.21,
      0.19,
      body,
    );
    return { body, legs, arms, hands };
  }
  const kicker = athlete(false),
    keeper = athlete(true);
  keeper.body.rotation.y = Math.PI;
  const ballTex = texture(512, 256, (c) => {
    c.fillStyle = "#fbf9e9";
    c.fillRect(0, 0, 512, 256);
    for (let row = 0; row < 5; row++)
      for (let col = -1; col < 8; col++) {
        const x = col * 85 + (row % 2) * 42,
          y = row * 62 + 4;
        c.beginPath();
        for (let i = 0; i < 5; i++) {
          const a = (i * Math.PI * 2) / 5 - 0.5;
          c.lineTo(x + 21 * Math.cos(a), y + 17 * Math.sin(a));
        }
        c.closePath();
        c.fillStyle = "#172431";
        c.fill();
      }
  });
  const ball = mesh(
    new T.SphereGeometry(0.11, 32, 20),
    new T.MeshStandardMaterial({ map: ballTex }),
    0,
    0.11,
    11,
  );
  const sight = mesh(
    new T.RingGeometry(0.104, 0.137, 32),
    new T.MeshBasicMaterial({ color: 0xc2ff49, depthTest: false }),
    0,
    1.22,
    0.12,
  );
  sight.castShadow = false;
  sight.renderOrder = 5;
  let active = false,
    enabled = false,
    action = null,
    last = 0;
  const startPosition = new T.Vector3(-1.85, 0, 12.5);
  const contactPoint = new T.Vector3();
  let frameId = 0;
  const ray = new T.Raycaster(),
    plane = new T.Plane(new T.Vector3(0, 0, 1), 0);
  function aim(e) {
    if (!enabled) return;
    const rect = renderer.domElement.getBoundingClientRect();
    ray.setFromCamera(
      {
        x: (2 * (e.clientX - rect.left)) / rect.width - 1,
        y: 1 - (2 * (e.clientY - rect.top)) / rect.height,
      },
      camera,
    );
    const point = ray.ray.intersectPlane(plane, contactPoint);
    sight.visible = !!point && Math.abs(point.x) <= 3.66 && point.y >= 0 && point.y <= 2.44;
    renderer.domElement.style.cursor = sight.visible ? "crosshair" : "default";
    if (!sight.visible) return;
    sight.position.set(point.x, point.y, 0.12);
    if (e.type === "pointerdown" && e.button === 0)
      onAim(Math.round((point.x / 3.66) * 100), Math.round((point.y / 2.44) * 100));
  }
  renderer.domElement.onpointermove = aim;
  renderer.domElement.onpointerdown = aim;
  renderer.domElement.onpointerleave = () => (sight.visible = false);
  function resize() {
    const w = host.clientWidth,
      h = host.clientHeight;
    renderer.setSize(w, h, false);
    camera.aspect = w / h;
    camera.position.set(-0.65, 2.38, Math.max(18.9, 11 / camera.aspect));
    camera.lookAt(0, 0.64, 4);
    camera.updateProjectionMatrix();
    camera.updateMatrixWorld();
  }
  new ResizeObserver(resize).observe(host);
  function reset() {
    kicker.body.position.set(-1.85, 0, 12.5);
    kicker.body.rotation.set(0, -0.52, 0);
    keeper.body.position.set(0, 0, 0.08);
    keeper.body.rotation.set(0, Math.PI, 0);
    ball.position.set(0, 0.11, 11);
    sight.visible = false;
    for (const p of [kicker, keeper])
      for (const leg of p.legs) {
        leg.hip.rotation.x = 0;
        leg.knee.rotation.x = 0;
      }
  }
  function keeperStance(step = 0, stride = 0) {
    keeper.legs.forEach(({ hip, knee }, index) => {
      hip.rotation.x = -0.15 + Math.sin(step + index * Math.PI) * stride;
      knee.rotation.x = 0.30 + Math.abs(Math.sin(step + index * Math.PI)) * stride;
    });
  }

  function idle(t) {
    kicker.body.position.y = 0.009 * (1 + Math.sin(t * 2.7));
    kicker.arms.forEach((v, i) => (v.rotation.x = 0.07 * Math.sin(t * 2 + i)));
    keeper.body.position.x = 0.42 * Math.sin(t * 2);
    keeper.body.position.y = -0.025 + 0.025 * Math.abs(Math.sin(t * 4));
    keeperStance();
    keeper.arms.forEach(
      (v, i) => (v.rotation.z = (i ? 1 : -1) * (0.78 + 0.09 * Math.sin(t * 4))),
    );
  }

  function runUp(run, strength) {
    kicker.body.position.set(
      -1.85 + 1.71 * run,
      0.036 * Math.abs(Math.sin(run * Math.PI * 3)),
      12.5 - 1.31 * run,
    );
    kicker.legs.forEach(({ hip, knee }, i) => {
      hip.rotation.x = 0.55 * Math.sin(run * Math.PI * 3 + i * Math.PI);
      knee.rotation.x = -0.48 * Math.abs(Math.sin(run * Math.PI * 3 + i));
    });
    const swing = 0.08 + 0.35 * strength;
    const windup = T.MathUtils.smoothstep(run, 0.55, 0.83);
    const followThrough = T.MathUtils.smoothstep(run, 0.83, 1);
    kicker.legs[1].hip.rotation.x += swing * (2 * followThrough - windup);
    const approach = T.MathUtils.smoothstep(run, 0.85, 1);
    kicker.legs[1].boot.getWorldPosition(contactPoint);
    kicker.body.position.x -= contactPoint.x * approach;
    kicker.body.position.z += (11.18 - contactPoint.z) * approach;
    kicker.arms.forEach(
      (v, i) => (v.rotation.x = -(0.25 + 0.4 * strength) * Math.sin(run * Math.PI * 3 + i * Math.PI)),
    );
  }

  function keeperMove(shot, elapsed, progress, x, y, save) {
    const keeperX = (Number(shot.keeperX) * 3.66) / 100;
    const keeperY = (Number(shot.keeperY) * 2.44) / 100;
    const guessedSide = ((shot.keeperZone - 1) % 3) - 1;
    const anticipation = T.MathUtils.smoothstep(progress, 0, 0.5);
    const reaction = T.MathUtils.smoothstep(elapsed, 0.20, 0.35);
    const approach = T.MathUtils.smoothstep(progress, 0, 1);
    const correction = reaction * approach;
    const guessX = T.MathUtils.lerp(action.keeperStart, 2.18 * guessedSide, anticipation);
    const side = Math.sign((save ? x : keeperX) - action.keeperStart) || 1;
    const walking = shot.flightTime > 0.8;
    const lowBall = save && y < 0.31;
    const effort = Math.min(1, Math.abs(keeperX - action.keeperStart) / 1.65);
    const dive = T.MathUtils.smoothstep(progress, walking ? 0.72 : 0.06, 1);
    const height = save ? y : keeperY;

    keeper.body.position.set(T.MathUtils.lerp(guessX, keeperX, correction), 0, 0.10);
    keeper.body.rotation.z = side * dive * effort * (lowBall && !walking ? 1.08 : 0.78);
    keeperStance(elapsed * 12, walking ? 0.38 * effort * Math.sin(Math.PI * progress) : 0);
    keeper.arms.forEach((arm, index) => {
      const armSide = index ? 1 : -1;
      arm.rotation.z = armSide * (0.78 + dive * (height > 1.45 ? 1.86 : 0.66));
      arm.rotation.x = -0.25 * dive;
    });
    keeper.body.position.y = Math.sin(progress * Math.PI) * (walking ? 0.04 : 0.35 * effort)
      + Math.max(0, height - 1.60) * dive;

    if (save && dive > 0) {
      const index = side > 0 ? 0 : 1;
      const limb = lowBall ? keeper.legs[index].boot : keeper.hands[index];
      const contact = limb.getWorldPosition(contactPoint);
      keeper.body.position.x += (x - contact.x) * dive;
      keeper.body.position.y += (y - contact.y) * dive;
      keeper.body.position.z += (0.30 - contact.z) * dive;
    }
    let lift = 0;
    for (const leg of keeper.legs) {
      leg.boot.getWorldPosition(contactPoint);
      lift = Math.max(lift, 0.075 - contactPoint.y);
    }
    keeper.body.position.y += lift;
    return side;
  }

  function animateShot(t) {
    const { shot, start, done } = action;
    const elapsed = t - start;
    const strength = Number(shot.power) / 100;
    const runTime = 0.98 - 0.36 * strength;
    runUp(Math.min(1, elapsed / runTime), strength);
    const flight = Number(shot.flightTime) * 1.12;
    const flightElapsed = Math.max(0, elapsed - runTime);
    const u = Math.min(1, flightElapsed / flight);
    const x = (Number(shot.actualX) * 3.66) / 100;
    const y = (Number(shot.actualY) * 2.44) / 100;
    const save = shot.result === "SAVE";
    const side = keeperMove(shot, flightElapsed, u, x, y, save);
    const rolling = T.MathUtils.smoothstep(y, 0.11, 0.55);
    const arc = (0.07 + 0.63 * strength) * rolling;
    ball.position.set(
      x * u,
      0.11 + (y - 0.11) * u + arc * Math.sin(Math.PI * u),
      11 - (save ? 10.70 : 11) * u,
    );
    ball.rotation.x = -T.MathUtils.lerp(98, 36 + 45 * strength, rolling) * u;
    if (u === 1) {
      if (!action.impact) {
        action.impact = true;
        action.onImpact();
      }
      const v = Math.min(1, (flightElapsed - flight) / 0.55);
      if (shot.result === "GOAL" || shot.result === "MISS") {
        const isGoal = shot.result === "GOAL";
        ball.position.z = -(isGoal ? 1.28 : 3.3) * v;
        const drop = !isGoal && y > 2.44 ? T.MathUtils.smoothstep(v, 0.45, 1) : v;
        ball.position.y = Math.max(0.11, y * (1 - drop * drop));
      } else if (save && shot.flightTime > 0.8) {
        ball.position.z += 0.18 * v;
        ball.position.y = Math.max(0.11, y * (1 - 0.12 * v));
      } else {
        ball.position.z += (1 + strength) * v;
        ball.position.x += (shot.result === "POST" ? -Math.sign(x) : side) * 0.63 * v;
        ball.position.y = Math.max(0.11, y * (1 - v) + 0.23 * Math.sin(Math.PI * v));
      }
    }
    const recovery = T.MathUtils.smoothstep(
      elapsed,
      runTime + flight + 0.5,
      runTime + flight + 1.12,
    );
    if (recovery > 0) {
      kicker.body.position.lerp(startPosition, recovery);
      keeper.body.position.multiplyScalar(1 - recovery);
      keeper.body.rotation.z *= 1 - recovery;
      for (const athlete of [kicker, keeper]) {
        for (const leg of athlete.legs) {
          leg.hip.rotation.x *= 1 - recovery;
          leg.knee.rotation.x *= 1 - recovery;
        }
      }
      ball.scale.setScalar(1 - recovery);
    }
    if (recovery === 1) {
      action = null;
      reset();
      ball.scale.setScalar(1);
      done();
    }
  }

  function draw(now) {
    if (!active) return;
    frameId = requestAnimationFrame(draw);
    if (now - last < 25) return;
    last = now;
    if (action) animateShot(now / 1000);
    else idle(now / 1000);
    renderer.render(scene, camera);
  }
  reset();
  resize();
  return {
    show() {
      if (!active) {
        active = true;
        reset();
        frameId = requestAnimationFrame(draw);
      }
    },
    hide() {
      cancelAnimationFrame(frameId);
      active = false;
      enabled = false;
    },
    enable(value) {
      enabled = value;
      if (!value) sight.visible = false;
    },
    shoot(shot, onImpact) {
      return new Promise((done) => {
        action = {
          shot,
          done,
          onImpact,
          start: performance.now() / 1000,
          keeperStart: keeper.body.position.x,
        };
      });
    },
  };
}

type ThreeModule = typeof import('three')

const COLORS = {
  ink: 0x111111,
  cream: 0xfffdf6,
  paper: 0xf4f0e6,
  path: 0xe8e1d2,
  yellow: 0xf5c84c,
  blue: 0x1d4ed8,
  lightBlue: 0xdceeff,
  glass: 0x3f6fb5,
  stone: 0x292725,
  stoneLight: 0x5b554d,
  roofBlue: 0x3f72b8,
  roofBlueLight: 0x5c8fce,
  white: 0xffffff,
  grass: 0x8fbf7a,
  grassDark: 0x6da765,
  leaf: 0x4f9a54,
  leafLight: 0x74b96c,
  leafDark: 0x2f7c46,
  trunk: 0x7a5a3a,
  court: 0x66b6af,
  courtLine: 0xfffdf6,
  road: 0x8e877b,
  roadLight: 0xa39b8e,
  red: 0xd64545,
  sun: 0xffbd45,
  sunLight: 0xffe08a,
  garden: 0x7fb36d,
} as const

export function createHeroAsramaScene(
  THREE: ThreeModule,
  canvas: HTMLCanvasElement,
  container: HTMLElement,
): (() => void) | null {
  let renderer: import('three').WebGLRenderer
  try {
    renderer = new THREE.WebGLRenderer({
      canvas,
      antialias: true,
      alpha: true,
      powerPreference: 'high-performance',
    })
  } catch {
    return null
  }

  renderer.setClearColor(0x000000, 0)
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2))

  const scene = new THREE.Scene()
  const camera = new THREE.OrthographicCamera(-12, 12, 6, -6, 0.1, 120)

  const ambient = new THREE.AmbientLight(0xffffff, 2.1)
  const key = new THREE.DirectionalLight(0xfff5dc, 2.2)
  key.position.set(7, 14, 12)
  const fill = new THREE.DirectionalLight(0x9fc0ff, 0.85)
  fill.position.set(-8, 5, 8)
  scene.add(ambient, key, fill)

  const materials = new Map<number, import('three').MeshLambertMaterial>()
  const lineMaterial = new THREE.LineBasicMaterial({ color: COLORS.ink })
  const geometries: import('three').BufferGeometry[] = []

  const material = (color: number) => {
    let item = materials.get(color)
    if (!item) {
      item = new THREE.MeshLambertMaterial({ color, side: THREE.DoubleSide })
      materials.set(color, item)
    }
    return item
  }

  const addGeometry = <T extends import('three').BufferGeometry>(geometry: T) => {
    geometries.push(geometry)
    return geometry
  }

  const mesh = (
    geometry: import('three').BufferGeometry,
    color: number,
    outline = true,
  ): import('three').Mesh => {
    const item = new THREE.Mesh(addGeometry(geometry), material(color))
    if (outline) {
      const edges = addGeometry(new THREE.EdgesGeometry(geometry, 24))
      item.add(new THREE.LineSegments(edges, lineMaterial))
    }
    return item
  }

  const addBox = (
    parent: import('three').Object3D,
    width: number,
    height: number,
    depth: number,
    color: number,
    x: number,
    y: number,
    z: number,
    options: { outline?: boolean; rotationZ?: number; rotationX?: number; rotationY?: number } = {},
  ) => {
    const item = mesh(new THREE.BoxGeometry(width, height, depth), color, options.outline)
    item.position.set(x, y, z)
    if (options.rotationZ) item.rotation.z = options.rotationZ
    if (options.rotationX) item.rotation.x = options.rotationX
    if (options.rotationY) item.rotation.y = options.rotationY
    parent.add(item)
    return item
  }

  const triangleGeometry = (width: number, height: number, depth: number) => {
    const shape = new THREE.Shape()
    shape.moveTo(-width / 2, 0)
    shape.lineTo(width / 2, 0)
    shape.lineTo(0, height)
    shape.closePath()
    const geometry = new THREE.ExtrudeGeometry(shape, {
      depth,
      bevelEnabled: false,
      steps: 1,
    })
    geometry.translate(0, 0, -depth / 2)
    return geometry
  }

  const hipRoofGeometry = (length: number, depth: number, height: number) => {
    const halfLength = length / 2
    const halfDepth = depth / 2
    const ridgeHalf = Math.max(0.04, (length - depth) / 2)
    const vertices = new Float32Array([
      -halfLength,
      0,
      -halfDepth,
      halfLength,
      0,
      -halfDepth,
      halfLength,
      0,
      halfDepth,
      -halfLength,
      0,
      halfDepth,
      -ridgeHalf,
      height,
      0,
      ridgeHalf,
      height,
      0,
    ])
    const indices = [3, 2, 5, 3, 5, 4, 1, 0, 4, 1, 4, 5, 2, 1, 5, 0, 3, 4]
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute('position', new THREE.BufferAttribute(vertices, 3))
    geometry.setIndex(indices)
    geometry.computeVertexNormals()
    return geometry
  }

  const addHipRoof = (
    parent: import('three').Object3D,
    length: number,
    depth: number,
    height: number,
    color: number,
    x: number,
    y: number,
    z: number,
  ) => {
    const item = mesh(hipRoofGeometry(length, depth, height), color)
    item.position.set(x, y, z)
    parent.add(item)
    return item
  }

  const addWindowZ = (
    parent: import('three').Object3D,
    x: number,
    y: number,
    z: number,
    width = 0.34,
    height = 0.68,
  ) => {
    addBox(parent, width + 0.12, height + 0.12, 0.06, COLORS.cream, x, y, z)
    addBox(parent, width, height, 0.08, COLORS.glass, x, y, z + 0.01)
  }

  const addTree = (parent: import('three').Object3D, x: number, z: number, scale: number) => {
    addBox(parent, 0.24 * scale, 1.25 * scale, 0.24 * scale, COLORS.trunk, x, 0.62 * scale, z)
    addBox(parent, 1.05 * scale, 0.82 * scale, 1.0 * scale, COLORS.leafDark, x, 1.42 * scale, z)
    addBox(
      parent,
      0.92 * scale,
      0.66 * scale,
      0.9 * scale,
      COLORS.leaf,
      x - 0.2 * scale,
      1.98 * scale,
      z + 0.08 * scale,
    )
    addBox(
      parent,
      0.68 * scale,
      0.5 * scale,
      0.66 * scale,
      COLORS.leafLight,
      x + 0.18 * scale,
      2.3 * scale,
      z + 0.1 * scale,
    )
  }

  const addPalm = (parent: import('three').Object3D, x: number, z: number) => {
    addBox(parent, 0.18, 3.1, 0.18, COLORS.trunk, x, 1.55, z)
    addBox(parent, 0.26, 0.16, 1.55, COLORS.leaf, x, 3.12, z - 0.55, { outline: true })
    addBox(parent, 0.26, 0.16, 1.55, COLORS.leaf, x, 3.12, z + 0.55, { outline: true })
    addBox(parent, 1.55, 0.16, 0.26, COLORS.leaf, x - 0.55, 3.14, z, { outline: true })
    addBox(parent, 1.55, 0.16, 0.26, COLORS.leaf, x + 0.55, 3.14, z, { outline: true })
    addBox(parent, 0.7, 0.22, 0.7, COLORS.leafLight, x, 3.25, z)
  }

  const addBush = (parent: import('three').Object3D, x: number, z: number, scale = 1) => {
    addBox(parent, 0.58 * scale, 0.36 * scale, 0.5 * scale, COLORS.leaf, x, 0.18 * scale, z)
    addBox(
      parent,
      0.32 * scale,
      0.3 * scale,
      0.32 * scale,
      COLORS.leafLight,
      x + 0.22 * scale,
      0.28 * scale,
      z + 0.12 * scale,
    )
    addBox(parent, 0.13, 0.13, 0.13, COLORS.cream, x - 0.12 * scale, 0.42 * scale, z + 0.1 * scale)
    addBox(parent, 0.11, 0.11, 0.11, COLORS.yellow, x + 0.12 * scale, 0.46 * scale, z - 0.1 * scale)
  }

  const addLamp = (parent: import('three').Object3D, x: number, z: number) => {
    addBox(parent, 0.09, 1.15, 0.09, COLORS.ink, x, 0.57, z)
    addBox(parent, 0.32, 0.28, 0.32, COLORS.yellow, x, 1.23, z)
    addBox(parent, 0.36, 0.08, 0.36, COLORS.ink, x, 1.4, z)
  }

  const addFloor2Stairs = (
    parent: import('three').Object3D,
    x: number,
    topZ: number,
    landingY: number,
    steps: number,
    width: number,
  ) => {
    const run = 0.24
    const rise = landingY / steps
    for (let index = 0; index < steps; index += 1) {
      const height = landingY - index * rise
      addBox(parent, width, height, run, COLORS.cream, x, height / 2, topZ + index * run)
    }
    const topStepZ = topZ
    const bottomStepZ = topZ + (steps - 1) * run
    for (const side of [-1, 1]) {
      const railX = x + side * (width / 2 - 0.045)
      for (let index = 0; index < steps; index += 2) {
        const stepHeight = landingY - index * rise
        const postHeight = 0.56
        addBox(
          parent,
          0.055,
          postHeight,
          0.055,
          COLORS.yellow,
          railX,
          stepHeight + postHeight / 2,
          topZ + index * run,
        )
      }
      const handrailLength = Math.hypot(bottomStepZ - topStepZ, landingY - rise)
      const handrailY = (landingY + rise) / 2 + 0.56
      addBox(
        parent,
        0.06,
        0.06,
        handrailLength,
        COLORS.yellow,
        railX,
        handrailY,
        (topStepZ + bottomStepZ) / 2,
        { rotationX: Math.atan2(landingY - rise, bottomStepZ - topStepZ) },
      )
    }
    addBox(parent, width + 0.16, 0.14, 0.5, COLORS.cream, x, landingY - 0.02, topZ - 0.16)
    for (const side of [-1, 1]) {
      addBox(
        parent,
        0.055,
        0.56,
        0.055,
        COLORS.yellow,
        x + side * (width / 2 + 0.03),
        landingY + 0.26,
        topZ - 0.34,
      )
    }
  }

  const world = new THREE.Group()
  scene.add(world)

  addBox(world, 100, 0.5, 60, COLORS.grass, 0, -0.25, 15)

  const building = new THREE.Group()
  world.add(building)

  addBox(building, 13.6, 0.2, 4.2, COLORS.path, 0, 0.1, 0.3)

  for (const side of [-1, 1]) {
    const wingX = side * 4.15
    addBox(building, 4.52, 0.38, 2.36, COLORS.cream, wingX, 0.19, -0.1)
    addBox(building, 4.5, 2.9, 2.3, COLORS.yellow, wingX, 1.45, -0.1)
    addBox(building, 4.56, 0.12, 0.07, COLORS.cream, wingX, 1.55, 1.07)
    addBox(building, 4.56, 0.12, 0.07, COLORS.cream, wingX, 2.62, 1.07)
    addBox(building, 4.58, 0.12, 2.36, COLORS.white, wingX, 2.92, -0.1)
    addHipRoof(building, 4.95, 2.75, 1.34, COLORS.roofBlue, wingX, 2.98, -0.1)
    addBox(building, 0.75, 0.16, 0.24, COLORS.roofBlueLight, wingX, 4.2, -0.1)

    for (const offset of [-0.98, 0, 0.98]) {
      addBox(building, 0.12, 2.2, 0.08, COLORS.white, wingX + offset, 1.5, 1.09)
    }
    for (const y of [1.02, 2.05]) {
      for (const offset of [-1.45, -0.48, 0.48, 1.45]) {
        addWindowZ(building, wingX + offset, y, 1.08)
      }
    }
  }

  addFloor2Stairs(building, -2.36, 1.28, 1.7, 8, 0.74)
  addFloor2Stairs(building, 2.36, 1.28, 1.7, 8, 0.74)

  const center = new THREE.Group()
  center.position.z = 1.15
  building.add(center)

  addBox(center, 2.0, 3.6, 2.2, COLORS.cream, 0, 1.8, 0)
  addBox(building, 0.95, 3.9, 3.3, COLORS.stone, -1.48, 1.95, 1.2)
  addBox(building, 0.95, 3.9, 3.3, COLORS.stone, 1.48, 1.95, 1.2)

  for (const side of [-1, 1]) {
    for (let row = 0; row < 4; row += 1) {
      for (let col = 0; col < 2; col += 1) {
        addBox(
          building,
          0.17,
          0.17,
          0.04,
          COLORS.stoneLight,
          side * (1.27 + col * 0.4),
          0.7 + row * 0.82,
          2.87,
        )
      }
    }
  }

  for (const side of [-1, 1]) {
    addBox(center, 0.34, 2.75, 0.08, COLORS.glass, side * 0.72, 1.58, 1.14)
    for (const y of [1.25, 1.92, 2.6]) {
      addBox(center, 0.46, 0.07, 0.11, COLORS.white, side * 0.72, y, 1.19)
    }
  }

  addBox(center, 1.04, 1.85, 0.08, COLORS.cream, 0, 0.94, 1.13)
  addBox(center, 0.72, 1.55, 0.09, COLORS.stone, 0, 0.8, 1.18)
  addBox(center, 0.055, 1.55, 0.11, COLORS.cream, 0, 0.8, 1.23)

  addBox(center, 2.2, 0.15, 0.84, COLORS.white, 0, 2.28, 1.43)
  addBox(center, 2.05, 0.08, 0.08, COLORS.white, 0, 3.08, 1.82)
  addBox(center, 1.96, 0.06, 0.07, COLORS.white, 0, 2.4, 1.82)
  for (let index = 0; index < 8; index += 1) {
    addBox(center, 0.06, 0.66, 0.06, COLORS.white, -0.87 + index * 0.249, 2.74, 1.82)
  }
  addBox(center, 0.09, 0.82, 0.09, COLORS.white, -1.0, 2.7, 1.43)
  addBox(center, 0.09, 0.82, 0.09, COLORS.white, 1.0, 2.7, 1.43)

  for (let index = 0; index < 3; index += 1) {
    const height = (3 - index) * 0.14
    addBox(center, 1.9, height, 0.26, COLORS.cream, 0, height / 2, 1.58 + index * 0.26)
  }

  const centralRoof = mesh(triangleGeometry(5.05, 2.15, 3.0), COLORS.roofBlue, true)
  centralRoof.position.set(0, 3.9, 0.02)
  center.add(centralRoof)

  const pediment = mesh(triangleGeometry(4.35, 1.68, 0.14), COLORS.cream, true)
  pediment.position.set(0, 4.0, 1.58)
  center.add(pediment)

  const pedimentInner = mesh(triangleGeometry(3.25, 1.2, 0.1), 0xf4e3b5, true)
  pedimentInner.position.set(0, 4.14, 1.66)
  center.add(pedimentInner)

  addBox(center, 0.3, 0.3, 0.06, COLORS.red, 0, 4.76, 1.73, {
    rotationZ: Math.PI / 4,
  })
  for (const x of [-0.72, 0.72]) {
    addBox(center, 0.18, 0.18, 0.06, COLORS.yellow, x, 4.58, 1.73, {
      rotationZ: Math.PI / 4,
    })
  }
  for (const x of [-1.18, 1.18]) {
    addBox(center, 0.14, 0.14, 0.06, COLORS.red, x, 4.38, 1.73, {
      rotationZ: Math.PI / 4,
    })
  }
  for (const x of [-0.3, 0.3]) {
    addBox(center, 0.13, 0.13, 0.06, COLORS.red, x, 4.24, 1.73, {
      rotationZ: Math.PI / 4,
    })
  }
  addBox(center, 4.4, 0.12, 0.3, COLORS.cream, 0, 3.92, 1.68, { outline: false })
  addBox(center, 0.42, 0.42, 0.42, COLORS.yellow, 0, 6.12, 0.05)

  addBox(world, 13.6, 0.08, 7.4, COLORS.road, 0, 0.04, 7.05)

  addBox(world, 8.8, 0.12, 4.6, COLORS.grassDark, 0, 0.1, 6.9)
  for (const z of [4.56, 9.24]) {
    addBox(world, 9.0, 0.18, 0.12, COLORS.cream, 0, 0.09, z)
  }
  for (const x of [-4.46, 4.46]) {
    addBox(world, 0.12, 0.18, 4.76, COLORS.cream, x, 0.09, 6.9)
  }

  addBox(world, 7.3, 0.1, 3.4, COLORS.court, 0, 0.17, 6.9)
  addBox(world, 7.34, 0.04, 0.07, COLORS.courtLine, 0, 0.24, 5.24, { outline: false })
  addBox(world, 7.34, 0.04, 0.07, COLORS.courtLine, 0, 0.24, 8.56, { outline: false })
  addBox(world, 0.07, 0.04, 3.36, COLORS.courtLine, -3.62, 0.24, 6.9, { outline: false })
  addBox(world, 0.07, 0.04, 3.36, COLORS.courtLine, 3.62, 0.24, 6.9, { outline: false })
  addBox(world, 0.07, 0.04, 3.36, COLORS.courtLine, 0, 0.24, 6.9, { outline: false })
  addBox(world, 3.1, 0.04, 0.06, COLORS.courtLine, -1.8, 0.24, 6.15, { outline: false })
  addBox(world, 3.1, 0.04, 0.06, COLORS.courtLine, 1.8, 0.24, 6.15, { outline: false })
  addBox(world, 3.1, 0.04, 0.06, COLORS.courtLine, -1.8, 0.24, 7.65, { outline: false })
  addBox(world, 3.1, 0.04, 0.06, COLORS.courtLine, 1.8, 0.24, 7.65, { outline: false })
  addBox(world, 0.08, 0.86, 0.08, COLORS.white, 0, 0.6, 5.18)
  addBox(world, 0.08, 0.86, 0.08, COLORS.white, 0, 0.6, 8.62)
  addBox(world, 0.05, 0.46, 3.3, COLORS.cream, 0, 0.72, 6.9, { outline: false })

  addBox(world, 1.7, 0.22, 2.7, COLORS.path, 0, 0.11, 4.05)

  for (const [x, z] of [
    [-3.2, 9.98],
    [-1.8, 9.98],
    [1.8, 9.98],
    [3.2, 9.98],
    [5.4, 9.98],
    [-5.4, 9.98],
  ] as const) {
    addBox(world, 0.62, 0.02, 0.12, COLORS.cream, x, 0.1, z, { outline: false })
  }
  for (const [x, z] of [
    [5.55, 5.55],
    [5.55, 7.15],
    [5.55, 8.75],
    [-5.55, 5.55],
    [-5.55, 7.15],
    [-5.55, 8.75],
  ] as const) {
    addBox(world, 0.12, 0.02, 0.62, COLORS.cream, x, 0.1, z, { outline: false })
  }
  for (const [x, z] of [
    [-3.4, 3.82],
    [3.4, 3.82],
  ] as const) {
    addBox(world, 0.62, 0.02, 0.12, COLORS.cream, x, 0.1, z, { outline: false })
  }

  addBox(world, 0.09, 3.0, 0.09, COLORS.yellow, 4.08, 1.5, 6.9)
  addBox(world, 0.42, 0.26, 0.04, COLORS.red, 4.3, 2.92, 6.9)
  addBox(world, 0.42, 0.26, 0.04, COLORS.white, 4.3, 2.66, 6.9)

  for (const [x, z] of [
    [-7.35, 4.0],
    [7.35, 4.0],
    [-7.35, 10.1],
    [7.35, 10.1],
  ] as const) {
    addLamp(world, x, z)
  }

  for (const side of [-1, 1]) {
    const benchX = side * 7.7
    addBox(world, 1.4, 0.14, 0.46, COLORS.blue, benchX, 0.57, 7.2)
    addBox(world, 1.4, 0.46, 0.14, COLORS.blue, benchX, 0.85, 7.44)
    addBox(world, 0.13, 0.46, 0.4, COLORS.stone, benchX - 0.57, 0.28, 7.2)
    addBox(world, 0.13, 0.46, 0.4, COLORS.stone, benchX + 0.57, 0.28, 7.2)
  }

  for (const [x, z, scale] of [
    [-17.4, 7.8, 1.0],
    [-17.2, 10.9, 0.95],
    [-16.2, 2.4, 1.05],
    [15.0, 6.8, 0.95],
    [-7.8, -4.8, 1.15],
    [-2.2, -5.4, 1.05],
    [2.5, -5.7, 1.25],
    [7.2, -5.0, 1.1],
    [11.4, -3.0, 1.2],
    [13.6, 0.8, 1.05],
    [11.8, 5.4, 1.05],
    [9.8, 8.8, 0.85],
    [-8.8, 9.7, 0.9],
    [10.8, 10.2, 0.9],
    [15.4, 9.9, 1.0],
  ] as const) {
    addTree(world, x, z, scale)
  }
  addPalm(world, 7.8, 9.3)

  for (const [x, z, scale] of [
    [-8.2, 4.4, 0.8],
    [-8.1, 10.3, 0.7],
    [9.4, 4.2, 0.9],
    [8.9, 10.2, 0.75],
    [7.8, 3.1, 0.7],
    [12.2, 3.4, 0.85],
    [-16.6, 5.4, 0.8],
    [-4.2, -3.8, 0.85],
    [9.4, -2.0, 0.8],
  ] as const) {
    addBush(world, x, z, scale)
  }

  for (const [x, z] of [
    [-5.7, 1.8],
    [5.7, 1.8],
  ] as const) {
    addBox(world, 2.0, 0.28, 0.6, COLORS.paper, x, 0.15, z)
    addBush(world, x - 0.5, z, 0.7)
    addBush(world, x + 0.5, z, 0.7)
  }

  const gateZ = 12.8
  const backZ = -7.0
  const sideX = 8.4
  const addFencePillar = (x: number, z: number, height = 1.45) => {
    addBox(world, 0.36, 0.16, 0.4, COLORS.cream, x, 0.08, z)
    addBox(world, 0.28, height - 0.32, 0.3, COLORS.stone, x, height / 2, z)
    addBox(world, 0.48, 0.16, 0.42, COLORS.cream, x, height + 0.07, z)
    addBox(world, 0.34, 0.1, 0.32, COLORS.cream, x, height + 0.19, z)
  }

  const addFenceSection = (x1: number, x2: number, z: number) => {
    const width = x2 - x1
    const centerX = (x1 + x2) / 2
    addBox(world, width, 0.32, 0.18, COLORS.stone, centerX, 0.16, z)
    addBox(world, width + 0.08, 0.08, 0.24, COLORS.cream, centerX, 0.36, z)
    addBox(world, width, 0.07, 0.09, COLORS.yellow, centerX, 1.1, z)
    addBox(world, width, 0.055, 0.08, COLORS.yellow, centerX, 0.68, z)
    for (let x = x1 + 0.22; x < x2 - 0.1; x += 0.28) {
      addBox(world, 0.05, 0.72, 0.05, COLORS.yellow, x, 0.78, z)
    }
  }

  const addFenceSectionZ = (x: number, z1: number, z2: number) => {
    const length = z2 - z1
    const centerZ = (z1 + z2) / 2
    addBox(world, 0.18, 0.32, length, COLORS.stone, x, 0.16, centerZ)
    addBox(world, 0.24, 0.08, length + 0.08, COLORS.cream, x, 0.36, centerZ)
    addBox(world, 0.09, 0.07, length, COLORS.yellow, x, 1.1, centerZ)
    addBox(world, 0.08, 0.055, length, COLORS.yellow, x, 0.68, centerZ)
    for (let z = z1 + 0.22; z < z2 - 0.1; z += 0.28) {
      addBox(world, 0.05, 0.72, 0.05, COLORS.yellow, x, 0.78, z)
    }
  }

  const addGateLeaf = (hingeX: number, direction: number) => {
    const startZ = gateZ + 0.15
    const length = 1.55
    const centerZ = startZ + length / 2
    addBox(world, 0.07, 0.07, length, COLORS.yellow, hingeX, 1.15, centerZ)
    addBox(world, 0.07, 0.07, length, COLORS.yellow, hingeX, 0.44, centerZ)
    addBox(world, 0.07, 0.78, 0.07, COLORS.yellow, hingeX, 0.8, startZ)
    addBox(world, 0.07, 0.78, 0.07, COLORS.yellow, hingeX, 0.8, startZ + length)
    for (let index = 1; index < 6; index += 1) {
      addBox(world, 0.05, 0.74, 0.05, COLORS.yellow, hingeX, 0.8, startZ + (length * index) / 6)
    }
    addBox(world, 0.09, 0.07, length, COLORS.yellow, hingeX + direction * 0.04, 0.8, centerZ)
  }

  addFencePillar(-8.4, gateZ)
  addFencePillar(-4.55, gateZ)
  addFencePillar(-1.62, gateZ)
  addFencePillar(1.62, gateZ)
  addFencePillar(4.55, gateZ)
  addFencePillar(8.4, gateZ)
  addFenceSection(-8.4, -4.55, gateZ)
  addFenceSection(4.55, 8.4, gateZ)

  const sidePillars = [12.8, 7.8, 2.8, -2.2, backZ]
  for (const side of [-1, 1]) {
    for (const z of sidePillars) {
      if (z !== gateZ) addFencePillar(side * sideX, z)
    }
    for (let index = 0; index < sidePillars.length - 1; index += 1) {
      addFenceSectionZ(side * sideX, sidePillars[index + 1], sidePillars[index])
    }
  }

  for (const x of [-4.2, 0, 4.2]) {
    addFencePillar(x, backZ)
  }
  addFenceSection(-sideX, -4.2, backZ)
  addFenceSection(-4.2, 0, backZ)
  addFenceSection(0, 4.2, backZ)
  addFenceSection(4.2, sideX, backZ)

  addBox(world, 2.95, 0.32, 0.22, COLORS.stone, 0, 0.16, gateZ)
  addBox(world, 2.9, 0.09, 0.26, COLORS.cream, 0, 0.36, gateZ)
  addBox(world, 2.7, 0.75, 0.15, COLORS.yellow, 0, 0.82, gateZ)
  addBox(world, 2.5, 0.09, 0.18, COLORS.cream, 0, 1.25, gateZ)
  addBox(world, 1.75, 0.08, 0.04, COLORS.ink, 0, 1.04, gateZ + 0.09, { outline: false })
  addBox(world, 2.05, 0.06, 0.04, COLORS.ink, 0, 0.86, gateZ + 0.09, { outline: false })
  addBox(world, 1.55, 0.08, 0.04, COLORS.ink, 0, 0.68, gateZ + 0.09, { outline: false })

  addBox(world, 3.55, 0.09, 0.8, COLORS.roofBlue, 0, 1.53, gateZ + 0.1)
  addBox(world, 3.62, 0.055, 0.16, COLORS.cream, 0, 1.61, gateZ + 0.48)
  for (const x of [-1.45, 1.45]) {
    addBox(world, 0.09, 1.02, 0.09, COLORS.cream, x, 1.02, gateZ + 0.44)
  }

  addGateLeaf(-1.74, 1)
  addGateLeaf(1.74, -1)
  addGateLeaf(-4.46, -1)
  addGateLeaf(4.46, 1)

  for (const x of [-3.08, 3.08]) {
    addBox(world, 2.7, 0.08, 4.2, COLORS.road, x, 0.04, 12.9)
    for (const edge of [-1.38, 1.38]) {
      addBox(world, 0.1, 0.16, 4.2, COLORS.cream, x + edge, 0.08, 12.9)
    }
  }

  const sun = new THREE.Group()
  sun.position.set(-18.0, 5.45, -4.2)
  world.add(sun)
  const sunHalo = mesh(new THREE.RingGeometry(0.9, 1.16, 24), COLORS.sunLight, false)
  sunHalo.position.z = -0.03
  sun.add(sunHalo)
  const sunCore = mesh(new THREE.CircleGeometry(0.86, 18), COLORS.sun, true)
  sun.add(sunCore)
  const sunGlow = mesh(new THREE.CircleGeometry(0.6, 18), COLORS.sunLight, false)
  sunGlow.position.z = 0.02
  sun.add(sunGlow)
  const sunShine = mesh(new THREE.CircleGeometry(0.22, 12), COLORS.cream, false)
  sunShine.position.set(-0.22, 0.2, 0.04)
  sun.add(sunShine)
  const sunRays = new THREE.Group()
  sun.add(sunRays)
  for (let index = 0; index < 12; index += 1) {
    const angle = (index * Math.PI) / 6
    const isLong = index % 2 === 0
    const rayLength = isLong ? 0.48 : 0.28
    const radius = isLong ? 1.44 : 1.34
    addBox(
      sunRays,
      isLong ? 0.13 : 0.1,
      rayLength,
      0.05,
      isLong ? COLORS.sun : COLORS.sunLight,
      Math.cos(angle) * radius,
      Math.sin(angle) * radius,
      0,
      { rotationZ: angle - Math.PI / 2, outline: true },
    )
  }

  const cloudGroups: {
    group: import('three').Group
    baseX: number
    baseY: number
    phase: number
  }[] = []
  const addCloud = (x: number, y: number, z: number, scale: number, phase: number) => {
    const group = new THREE.Group()
    group.position.set(x, y, z)
    addBox(group, 2.0 * scale, 0.34 * scale, 0.5 * scale, COLORS.cream, 0, 0, 0, { outline: true })
    addBox(
      group,
      1.0 * scale,
      0.34 * scale,
      0.48 * scale,
      COLORS.cream,
      0.95 * scale,
      0.25 * scale,
      0,
      {
        outline: true,
      },
    )
    addBox(
      group,
      0.78 * scale,
      0.3 * scale,
      0.46 * scale,
      COLORS.cream,
      -0.72 * scale,
      0.23 * scale,
      0,
      {
        outline: true,
      },
    )
    addBox(
      group,
      0.72 * scale,
      0.26 * scale,
      0.44 * scale,
      COLORS.cream,
      0.34 * scale,
      -0.14 * scale,
      0.02,
      {
        outline: true,
      },
    )
    world.add(group)
    cloudGroups.push({ group, baseX: x, baseY: y, phase })
  }
  addCloud(-8.0, 6.7, -4.0, 1.0, 0)
  addCloud(-12.6, 6.15, -4.6, 0.62, 1.1)
  addCloud(-5.2, 5.85, -4.4, 0.55, 2.2)
  addCloud(1.0, 6.9, -4.6, 1.1, 3.1)
  addCloud(4.7, 5.95, -4.2, 0.68, 4.4)
  addCloud(9.5, 6.4, -4.0, 1.0, 5.2)
  addCloud(12.8, 5.75, -4.5, 0.58, 0.8)
  addCloud(15.2, 6.6, -3.4, 0.88, 2.7)
  addCloud(7.1, 5.5, -4.9, 0.5, 3.8)

  const birds: {
    group: import('three').Group
    leftWing: import('three').Mesh
    rightWing: import('three').Mesh
    baseY: number
    phase: number
  }[] = []
  const addBird = (x: number, y: number, z: number, scale: number, phase: number) => {
    const group = new THREE.Group()
    group.position.set(x, y, z)
    const leftWing = addBox(
      group,
      0.44 * scale,
      0.08 * scale,
      0.05,
      COLORS.ink,
      -0.19 * scale,
      0,
      0,
      {
        rotationZ: -0.42,
        outline: false,
      },
    )
    const rightWing = addBox(
      group,
      0.44 * scale,
      0.08 * scale,
      0.05,
      COLORS.ink,
      0.19 * scale,
      0,
      0,
      {
        rotationZ: 0.42,
        outline: false,
      },
    )
    addBox(group, 0.16 * scale, 0.15 * scale, 0.07, COLORS.ink, 0, -0.02 * scale, 0, {
      outline: false,
    })
    world.add(group)
    birds.push({ group, leftWing, rightWing, baseY: y, phase })
  }
  addBird(-12.6, 5.95, -4.4, 0.95, 0)
  addBird(-11.0, 6.45, -4.6, 0.7, 1.2)
  addBird(-7.4, 5.85, -4.2, 0.85, 2.4)
  addBird(-4.6, 6.3, -4.7, 0.65, 3.5)
  addBird(5.4, 6.0, -4.9, 0.75, 4.3)

  addBox(world, 5.4, 0.08, 3.1, COLORS.garden, -15.2, 0.05, 11.2)
  for (let index = 0; index < 6; index += 1) {
    addBox(
      world,
      0.74,
      0.09,
      0.48,
      COLORS.path,
      -17.75 + index * 1.02,
      0.07,
      11.3 + Math.sin(index * 1.35) * 0.58,
      { outline: true, rotationY: 0.12 * (index % 2 === 0 ? 1 : -1) },
    )
  }
  for (const [x, z, scale, color] of [
    [-17.2, 12.35, 0.95, COLORS.cream],
    [-16.35, 10.15, 0.85, COLORS.yellow],
    [-15.1, 12.5, 1.0, COLORS.red],
    [-14.05, 10.2, 0.9, COLORS.cream],
    [-12.9, 12.15, 0.88, COLORS.lightBlue],
    [-12.45, 10.75, 0.8, COLORS.yellow],
  ] as const) {
    addBox(world, 0.06 * scale, 0.48 * scale, 0.06 * scale, COLORS.leafDark, x, 0.24 * scale, z, {
      outline: false,
    })
    addBox(world, 0.22 * scale, 0.2 * scale, 0.22 * scale, color, x, 0.58 * scale, z, {
      outline: true,
    })
    addBox(world, 0.08 * scale, 0.08 * scale, 0.24 * scale, COLORS.yellow, x, 0.58 * scale, z, {
      outline: false,
    })
  }
  for (let index = 0; index < 7; index += 1) {
    addBox(
      world,
      0.92,
      0.42,
      0.78,
      index % 2 === 0 ? COLORS.leaf : COLORS.leafDark,
      -18.05 + index * 0.94,
      0.21,
      9.3,
      { outline: true },
    )
  }

  const floaters = [
    {
      mesh: addBox(world, 0.24, 0.24, 0.24, COLORS.yellow, -9.8, 5.4, 2.4),
      phase: 0,
      baseY: 5.4,
    },
    {
      mesh: addBox(world, 0.18, 0.18, 0.18, COLORS.blue, -9.3, 5.8, 2.2),
      phase: 1.7,
      baseY: 5.8,
    },
    {
      mesh: addBox(world, 0.2, 0.2, 0.2, COLORS.lightBlue, 8.6, 5.0, 2.0),
      phase: 3.1,
      baseY: 5.0,
    },
  ]

  let reducedMotion =
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  let pointerX = 0
  let pointerY = 0
  let targetPointerX = 0
  let targetPointerY = 0
  let lastFrameTime = 0
  let frame = 0
  let visible = true

  const resize = () => {
    const width = container.clientWidth
    const height = container.clientHeight
    if (!width || !height) return
    renderer.setSize(width, height, false)
    const aspect = width / height
    const compact = width < 1024
    const target = { x: compact ? -0.7 : -5.0, y: 2.3, z: compact ? 0.8 : 0.8 }
    const desiredWidth = compact ? 14.5 : aspect >= 2.2 ? 29 : 31.5
    const viewHeight = compact
      ? Math.max(9.2, desiredWidth / aspect)
      : Math.max(11.4, desiredWidth / aspect)
    const actualWidth = viewHeight * aspect
    camera.left = -actualWidth / 2
    camera.right = actualWidth / 2
    camera.top = viewHeight / 2
    camera.bottom = -viewHeight / 2
    const yaw = compact ? 4.2 : 6.8
    camera.position.set(target.x + yaw, target.y + 5.8, target.z + (compact ? 22 : 24))
    camera.lookAt(target.x, target.y, target.z)
    camera.updateProjectionMatrix()
  }

  const renderFrame = (time = 0) => {
    const seconds = time / 1000
    if (!reducedMotion) {
      const delta =
        lastFrameTime > 0 ? Math.min(0.05, Math.max(0, seconds - lastFrameTime)) : 1 / 60
      lastFrameTime = seconds
      const ease = 1 - Math.exp(-delta * 5.5)
      pointerX += (targetPointerX - pointerX) * ease
      pointerY += (targetPointerY - pointerY) * ease
      world.rotation.y = pointerX * 0.028
      world.rotation.x = pointerY * 0.008
      for (const floater of floaters) {
        floater.mesh.position.y = floater.baseY + Math.sin(seconds * 1.25 + floater.phase) * 0.12
        floater.mesh.rotation.y = seconds * 0.35 + floater.phase
      }
      for (const bird of birds) {
        const flap = Math.sin(seconds * 4.4 + bird.phase) * 0.15
        bird.leftWing.rotation.z = -0.42 - flap
        bird.rightWing.rotation.z = 0.42 + flap
        bird.group.position.y = bird.baseY + Math.sin(seconds * 1.5 + bird.phase) * 0.08
      }
      sunRays.rotation.z = seconds * 0.08
      for (const cloud of cloudGroups) {
        cloud.group.position.x = cloud.baseX + Math.sin(seconds * 0.14 + cloud.phase) * 0.35
        cloud.group.position.y = cloud.baseY + Math.sin(seconds * 0.5 + cloud.phase) * 0.04
      }
    }
    renderer.render(scene, camera)
  }

  const animate = (time: number) => {
    if (!visible) return
    renderFrame(time)
    frame = window.requestAnimationFrame(animate)
  }

  const start = () => {
    window.cancelAnimationFrame(frame)
    if (reducedMotion) {
      renderFrame()
      return
    }
    frame = window.requestAnimationFrame(animate)
  }

  const stop = () => {
    window.cancelAnimationFrame(frame)
    frame = 0
  }

  resize()
  renderFrame()
  start()

  const handlePointerMove = (event: PointerEvent) => {
    if (reducedMotion) return
    const rect = container.getBoundingClientRect()
    targetPointerX = ((event.clientX - rect.left) / rect.width - 0.5) * 2
    targetPointerY = ((event.clientY - rect.top) / rect.height - 0.5) * 2
  }
  const handlePointerLeave = () => {
    targetPointerX = 0
    targetPointerY = 0
  }
  container.addEventListener('pointerenter', handlePointerMove)
  container.addEventListener('pointermove', handlePointerMove)
  container.addEventListener('pointerleave', handlePointerLeave)

  const resizeObserver =
    typeof ResizeObserver !== 'undefined'
      ? new ResizeObserver(() => {
          resize()
          if (reducedMotion || !visible) renderFrame()
        })
      : null
  resizeObserver?.observe(container)

  const handleWindowResize = () => {
    resize()
    if (reducedMotion || !visible) renderFrame()
  }
  if (!resizeObserver) window.addEventListener('resize', handleWindowResize)

  const intersectionObserver =
    typeof IntersectionObserver !== 'undefined'
      ? new IntersectionObserver((entries) => {
          visible = entries[0]?.isIntersecting ?? true
          if (visible) start()
          else stop()
        })
      : null
  intersectionObserver?.observe(container)

  const motionQuery =
    typeof window.matchMedia === 'function'
      ? window.matchMedia('(prefers-reduced-motion: reduce)')
      : null
  const handleMotionChange = (event: MediaQueryListEvent) => {
    reducedMotion = event.matches
    if (reducedMotion) {
      stop()
      pointerX = 0
      pointerY = 0
      targetPointerX = 0
      targetPointerY = 0
      lastFrameTime = 0
      world.rotation.set(0, 0, 0)
      renderFrame()
    } else {
      start()
    }
  }
  motionQuery?.addEventListener('change', handleMotionChange)

  const handleVisibility = () => {
    if (document.hidden) stop()
    else if (visible) start()
  }
  document.addEventListener('visibilitychange', handleVisibility)

  return () => {
    stop()
    container.removeEventListener('pointerenter', handlePointerMove)
    container.removeEventListener('pointermove', handlePointerMove)
    container.removeEventListener('pointerleave', handlePointerLeave)
    window.removeEventListener('resize', handleWindowResize)
    document.removeEventListener('visibilitychange', handleVisibility)
    motionQuery?.removeEventListener('change', handleMotionChange)
    resizeObserver?.disconnect()
    intersectionObserver?.disconnect()
    for (const geometry of geometries) geometry.dispose()
    for (const item of materials.values()) item.dispose()
    lineMaterial.dispose()
    renderer.dispose()
  }
}

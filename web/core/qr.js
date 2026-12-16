// Zero-dependency QR Code SVG generator (Byte mode, ECC Level L, Versions 1..10).
// Covers URLs up to 271 UTF-8 bytes cleanly offline without external dependencies.

const ECC_L_TABLE = [
  // [version, totalCodewords, ecPerBlock, blocks]
  [1, 26, 7, 1],
  [2, 44, 10, 1],
  [3, 70, 15, 1],
  [4, 100, 20, 1],
  [5, 134, 26, 1],
  [6, 172, 18, 2],
  [7, 196, 20, 2],
  [8, 242, 24, 2],
  [9, 292, 30, 2],
  [10, 346, 18, 4],
]

const VER_INFO = {
  7: 0x07c94,
  8: 0x085bc,
  9: 0x09a99,
  10: 0x0a4d3,
}

const ALIGN_POS = [
  [],
  [],
  [6, 18],
  [6, 22],
  [6, 26],
  [6, 30],
  [6, 34],
  [6, 22, 38],
  [6, 24, 42],
  [6, 26, 46],
  [6, 28, 50],
]

function gfMul(x, y) {
  let r = 0
  while (y > 0) {
    if (y & 1) r ^= x
    y >>>= 1
    x = (x << 1) ^ (x & 0x80 ? 0x11d : 0)
  }
  return r
}

function rsGenerator(degree) {
  let g = [1]
  let root = 1
  for (let i = 0; i < degree; i++) {
    const next = new Array(g.length + 1).fill(0)
    for (let j = 0; j < g.length; j++) {
      next[j] ^= g[j]
      next[j + 1] ^= gfMul(g[j], root)
    }
    g = next
    root = gfMul(root, 2)
  }
  return g
}

function rsRemainder(data, ecLen) {
  const gen = rsGenerator(ecLen)
  const rem = new Array(ecLen).fill(0)
  for (const b of data) {
    const factor = b ^ rem.shift()
    rem.push(0)
    for (let i = 0; i < ecLen; i++) {
      rem[i] ^= gfMul(gen[i + 1], factor)
    }
  }
  return rem
}

function encodeBytes(text) {
  const bytes = Array.from(new TextEncoder().encode(text))
  let entry = null
  for (const row of ECC_L_TABLE) {
    const [ver, totalCW, ecPerBlock, blocks] = row
    const dataCW = totalCW - ecPerBlock * blocks
    const countBits = ver >= 10 ? 16 : 8
    const neededBits = 4 + countBits + bytes.length * 8
    if (neededBits <= dataCW * 8) {
      entry = row
      break
    }
  }
  if (!entry) return null

  const [ver, totalCW, ecPerBlock, blocks] = entry
  const dataCW = totalCW - ecPerBlock * blocks
  const countBits = ver >= 10 ? 16 : 8

  const bits = []
  const pushBits = (val, len) => {
    for (let i = len - 1; i >= 0; i--) bits.push((val >>> i) & 1)
  }

  pushBits(0b0100, 4) // Byte mode
  pushBits(bytes.length, countBits)
  for (const b of bytes) pushBits(b, 8)

  const maxBits = dataCW * 8
  for (let i = 0; i < 4 && bits.length < maxBits; i++) bits.push(0)
  while (bits.length % 8 !== 0) bits.push(0)
  const padBytes = [0xec, 0x11]
  let padIdx = 0
  while (bits.length < maxBits) {
    pushBits(padBytes[padIdx % 2], 8)
    padIdx++
  }

  const data = []
  for (let i = 0; i < bits.length; i += 8) {
    let b = 0
    for (let j = 0; j < 8; j++) b = (b << 1) | bits[i + j]
    data.push(b)
  }

  const baseLen = Math.floor(dataCW / blocks)
  const extra = dataCW % blocks
  const dataBlocks = []
  const ecBlocks = []
  let offset = 0
  for (let b = 0; b < blocks; b++) {
    const len = baseLen + (b >= blocks - extra ? 1 : 0)
    const slice = data.slice(offset, offset + len)
    offset += len
    dataBlocks.push(slice)
    ecBlocks.push(rsRemainder(slice, ecPerBlock))
  }

  const out = []
  const maxDataLen = baseLen + (extra > 0 ? 1 : 0)
  for (let i = 0; i < maxDataLen; i++) {
    for (let b = 0; b < blocks; b++) {
      if (i < dataBlocks[b].length) out.push(dataBlocks[b][i])
    }
  }
  for (let i = 0; i < ecPerBlock; i++) {
    for (let b = 0; b < blocks; b++) {
      out.push(ecBlocks[b][i])
    }
  }
  return { ver, codewords: out }
}

function buildMatrix(ver, codewords) {
  const size = ver * 4 + 17
  const grid = Array.from({ length: size }, () => new Array(size).fill(0))
  const isFn = Array.from({ length: size }, () => new Array(size).fill(false))

  const setFn = (r, c, dark) => {
    if (r < 0 || r >= size || c < 0 || c >= size) return
    grid[r][c] = dark ? 1 : 0
    isFn[r][c] = true
  }

  const drawFinder = (r0, c0) => {
    for (let dr = -1; dr <= 7; dr++) {
      for (let dc = -1; dc <= 7; dc++) {
        const r = r0 + dr
        const c = c0 + dc
        if (r < 0 || r >= size || c < 0 || c >= size) continue
        const dist = Math.max(Math.abs(dr - 3), Math.abs(dc - 3))
        setFn(r, c, dist !== 2 && dist !== 4)
      }
    }
  }

  drawFinder(0, 0)
  drawFinder(0, size - 7)
  drawFinder(size - 7, 0)

  const aligns = ALIGN_POS[ver] || []
  for (const r of aligns) {
    for (const c of aligns) {
      if (isFn[r][c]) continue
      for (let dr = -2; dr <= 2; dr++) {
        for (let dc = -2; dc <= 2; dc++) {
          setFn(r + dr, c + dc, Math.max(Math.abs(dr), Math.abs(dc)) !== 1)
        }
      }
    }
  }

  for (let i = 8; i < size - 8; i++) {
    if (!isFn[6][i]) setFn(6, i, i % 2 === 0)
    if (!isFn[i][6]) setFn(i, 6, i % 2 === 0)
  }

  // Reserve format info & dark module
  for (let i = 0; i < 9; i++) {
    if (i !== 6) {
      isFn[8][i] = true
      isFn[i][8] = true
    }
  }
  for (let i = 0; i < 8; i++) {
    isFn[8][size - 1 - i] = true
    isFn[size - 1 - i][8] = true
  }
  setFn(size - 8, 8, true)

  if (ver >= 7) {
    for (let i = 0; i < 6; i++) {
      for (let j = 0; j < 3; j++) {
        isFn[i][size - 11 + j] = true
        isFn[size - 11 + j][i] = true
      }
    }
  }

  // Place data bits (mask 0: (r + c) % 2 === 0)
  let bitIdx = 0
  const totalBits = codewords.length * 8
  let up = true
  for (let right = size - 1; right >= 1; right -= 2) {
    if (right === 6) right = 5
    for (let i = 0; i < size; i++) {
      const r = up ? size - 1 - i : i
      for (let j = 0; j < 2; j++) {
        const c = right - j
        if (isFn[r][c]) continue
        let dark = false
        if (bitIdx < totalBits) {
          const cw = codewords[bitIdx >>> 3]
          dark = ((cw >>> (7 - (bitIdx & 7))) & 1) === 1
          bitIdx++
        }
        if ((r + c) % 2 === 0) dark = !dark
        grid[r][c] = dark ? 1 : 0
      }
    }
    up = !up
  }

  // Format bits for ECC Level L (01) + Mask 0 (000) -> 15-bit BCH: 0x77c4
  const fmt = 0x77c4
  for (let i = 0; i < 15; i++) {
    const bit = ((fmt >>> i) & 1) === 1
    if (i < 6) grid[8][i] = bit ? 1 : 0
    else if (i < 8) grid[8][i + 1] = bit ? 1 : 0
    else grid[8][size - 15 + i] = bit ? 1 : 0

    if (i < 8) grid[size - 1 - i][8] = bit ? 1 : 0
    else if (i < 9) grid[7][8] = bit ? 1 : 0
    else grid[14 - i][8] = bit ? 1 : 0
  }

  if (ver >= 7 && VER_INFO[ver] !== undefined) {
    const vbits = VER_INFO[ver]
    for (let i = 0; i < 18; i++) {
      const bit = ((vbits >>> i) & 1) === 1 ? 1 : 0
      const r = Math.floor(i / 3)
      const c = size - 11 + (i % 3)
      grid[r][c] = bit
      grid[c][r] = bit
    }
  }

  return grid
}

export function renderQrSvg(text, size = 180) {
  const encoded = encodeBytes(String(text || ''))
  if (!encoded) return ''
  const grid = buildMatrix(encoded.ver, encoded.codewords)
  const n = grid.length
  let rects = ''
  for (let r = 0; r < n; r++) {
    for (let c = 0; c < n; c++) {
      if (grid[r][c]) {
        rects += `<rect x="${c}" y="${r}" width="1" height="1"/>`
      }
    }
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${n} ${n}" width="${size}" height="${size}" shape-rendering="crispEdges"><rect width="${n}" height="${n}" fill="#ffffff"/><g fill="#0f172a">${rects}</g></svg>`
}

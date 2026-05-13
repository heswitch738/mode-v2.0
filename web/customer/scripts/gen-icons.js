const fs = require('fs')
const zlib = require('zlib')

const SIZE = 81
const buf = new Uint8Array(SIZE * SIZE * 4)
const ALPHA = new Float64Array(SIZE * SIZE)

function clear() { buf.fill(0); ALPHA.fill(0) }

function setPixel(x, y, a) {
  if (x < 0 || x >= SIZE || y < 0 || y >= SIZE) return
  const idx = y * SIZE + x
  ALPHA[idx] = Math.min(1, ALPHA[idx] + a)
}

function fillRect(x, y, w, h) {
  for (let j = Math.floor(y); j < y + h && j < SIZE; j++)
    for (let i = Math.floor(x); i < x + w && i < SIZE; i++)
      setPixel(i, j, 1)
}

function fillRoundRect(x, y, w, h, r) {
  for (let j = Math.floor(y); j < y + h && j < SIZE; j++) {
    for (let i = Math.floor(x); i < x + w && i < SIZE; i++) {
      let inside = true
      if (i < x + r && j < y + r) {
        const dx = (x + r) - i, dy = (y + r) - j
        inside = dx * dx + dy * dy <= r * r
      } else if (i > x + w - 1 - r && j < y + r) {
        const dx = i - (x + w - 1 - r), dy = (y + r) - j
        inside = dx * dx + dy * dy <= r * r
      } else if (i < x + r && j > y + h - 1 - r) {
        const dx = (x + r) - i, dy = j - (y + h - 1 - r)
        inside = dx * dx + dy * dy <= r * r
      } else if (i > x + w - 1 - r && j > y + h - 1 - r) {
        const dx = i - (x + w - 1 - r), dy = j - (y + h - 1 - r)
        inside = dx * dx + dy * dy <= r * r
      }
      if (inside) setPixel(i, j, 1)
    }
  }
}

function fillCircle(cx, cy, r) {
  const r2 = r * r
  for (let j = Math.floor(cy - r); j <= cy + r && j < SIZE; j++)
    for (let i = Math.floor(cx - r); i <= cx + r && i < SIZE; i++) {
      const dx = i - cx, dy = j - cy
      if (dx * dx + dy * dy <= r2) setPixel(i, j, 1)
    }
}

function fillTriangle(x0, y0, x1, y1, x2, y2) {
  const minX = Math.max(0, Math.floor(Math.min(x0, x1, x2)))
  const maxX = Math.min(SIZE - 1, Math.ceil(Math.max(x0, x1, x2)))
  const minY = Math.max(0, Math.floor(Math.min(y0, y1, y2)))
  const maxY = Math.min(SIZE - 1, Math.ceil(Math.max(y0, y1, y2)))
  function sign(ax, ay, bx, by, cx, cy) { return (ax - cx) * (by - cy) - (bx - cx) * (ay - cy) }
  for (let j = minY; j <= maxY; j++)
    for (let i = minX; i <= maxX; i++) {
      const d1 = sign(i, j, x0, y0, x1, y1)
      const d2 = sign(i, j, x1, y1, x2, y2)
      const d3 = sign(i, j, x2, y2, x0, y0)
      const hasNeg = (d1 < 0) || (d2 < 0) || (d3 < 0)
      const hasPos = (d1 > 0) || (d2 > 0) || (d3 > 0)
      if (!(hasNeg && hasPos)) setPixel(i, j, 1)
    }
}

function flush(r, g, b) {
  for (let i = 0; i < SIZE * SIZE; i++) {
    const off = i * 4
    buf[off] = r; buf[off + 1] = g; buf[off + 2] = b
    buf[off + 3] = Math.round(ALPHA[i] * 255)
  }
}

function writePNG(path) {
  const sig = Buffer.from([137, 80, 78, 71, 13, 10, 26, 10])
  function chunk(type, data) {
    const len = Buffer.alloc(4); len.writeUInt32BE(data.length)
    const t = Buffer.from(type)
    const raw = Buffer.concat([t, data])
    let c = 0xFFFFFFFF
    for (const b of raw) { c ^= b; for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (c & 1 ? 0xEDB88320 : 0) }
    const crc = Buffer.alloc(4); crc.writeUInt32BE((c ^ 0xFFFFFFFF) >>> 0)
    return Buffer.concat([len, t, data, crc])
  }
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(SIZE, 0); ihdr.writeUInt32BE(SIZE, 4)
  ihdr[8] = 8; ihdr[9] = 6; ihdr[10] = 0; ihdr[11] = 0; ihdr[12] = 0
  const raw = Buffer.alloc(SIZE * (1 + SIZE * 4))
  const bufB = Buffer.from(buf.buffer)
  for (let y = 0; y < SIZE; y++) {
    raw[y * (1 + SIZE * 4)] = 0
    bufB.copy(raw, y * (1 + SIZE * 4) + 1, y * SIZE * 4, (y + 1) * SIZE * 4)
  }
  const png = Buffer.concat([sig, chunk('IHDR', ihdr), chunk('IDAT', zlib.deflateSync(raw, { level: 9 })), chunk('IEND', Buffer.alloc(0))])
  fs.writeFileSync(path, png)
}

// ---- HOME ICON ----
function drawHome(r, g, b) {
  clear()
  fillTriangle(40, 14, 10, 40, 70, 40)
  fillRect(18, 40, 44, 30)
  fillRect(33, 50, 14, 20)
  const old = new Float64Array(ALPHA)
  ALPHA.fill(0)
  fillTriangle(40, 14, 10, 40, 70, 40)
  fillRect(18, 40, 44, 30)
  for (let i = 0; i < SIZE * SIZE; i++) ALPHA[i] = Math.min(old[i], ALPHA[i])
  fillRect(33, 50, 14, 20)
  flush(r, g, b)
}

// ---- ORDER ICON (bowl with steam) ----
function drawOrder(r, g, b) {
  clear()
  // Bowl body - rounded bottom
  fillRoundRect(12, 34, 56, 32, 16)
  // Bowl rim
  fillRoundRect(8, 30, 64, 10, 5)
  // Steam lines
  fillRoundRect(26, 12, 4, 16, 2)
  fillRoundRect(38, 8, 4, 20, 2)
  fillRoundRect(50, 12, 4, 16, 2)
  flush(r, g, b)
}

// ---- CART ICON (trolley cart) ----
function drawCart(r, g, b) {
  clear()
  // Cart handle (top right)
  fillRoundRect(48, 10, 6, 20, 3)
  fillRoundRect(34, 10, 18, 6, 3)
  // Cart basket - trapezoid shape (wider at top)
  fillRoundRect(12, 24, 56, 34, 4)
  const outer = new Float64Array(ALPHA)
  ALPHA.fill(0)
  fillRoundRect(16, 28, 48, 26, 3)
  const inner = new Float64Array(ALPHA)
  for (let i = 0; i < SIZE * SIZE; i++) ALPHA[i] = Math.max(0, outer[i] - inner[i])
  // Wheels
  fillCircle(26, 66, 6)
  fillCircle(54, 66, 6)
  // Wheel hubs (cut out center)
  const wheelOuter = new Float64Array(ALPHA)
  ALPHA.fill(0)
  fillCircle(26, 66, 2.5)
  fillCircle(54, 66, 2.5)
  const hubInner = new Float64Array(ALPHA)
  for (let i = 0; i < SIZE * SIZE; i++) ALPHA[i] = Math.max(0, wheelOuter[i] - hubInner[i])
  flush(r, g, b)
}

// ---- LIST ICON (document) ----
function drawList(r, g, b) {
  clear()
  fillRoundRect(16, 8, 48, 64, 6)
  const outline = new Float64Array(ALPHA)
  ALPHA.fill(0)
  fillRoundRect(20, 12, 40, 56, 4)
  const inner = new Float64Array(ALPHA)
  for (let i = 0; i < SIZE * SIZE; i++) ALPHA[i] = Math.max(0, outline[i] - inner[i])
  fillRect(28, 26, 24, 4)
  fillRect(28, 36, 24, 4)
  fillRect(28, 46, 24, 4)
  fillRect(28, 56, 16, 4)
  flush(r, g, b)
}

// ---- USER ICON ----
function drawUser(r, g, b) {
  clear()
  fillCircle(40, 26, 16)
  fillCircle(40, 26, 10)
  const headOuter = new Float64Array(ALPHA)
  ALPHA.fill(0)
  fillCircle(40, 26, 16)
  const headMask = new Float64Array(ALPHA)
  for (let i = 0; i < SIZE * SIZE; i++) ALPHA[i] = Math.max(0, headOuter[i] - headMask[i])
  ALPHA.fill(0)
  fillCircle(40, 26, 16)
  fillRoundRect(14, 52, 52, 24, 12)
  flush(r, g, b)
}

const dir = 'C:/Users/Y/Desktop/mode/web/customer/src/static/icons'

const icons = [
  { fn: drawHome,  normal: 'home.png',  active: 'home-active.png' },
  { fn: drawOrder, normal: 'order.png', active: 'order-active.png' },
  { fn: drawCart,  normal: 'cart.png',  active: 'cart-active.png' },
  { fn: drawList,  normal: 'list.png',  active: 'list-active.png' },
  { fn: drawUser,  normal: 'user.png',  active: 'user-active.png' },
]

icons.forEach(({ fn, normal, active }) => {
  fn(140, 145, 160)  // inactive: muted blue-gray
  writePNG(`${dir}/${normal}`)
  fn(91, 127, 255)   // active: fresh blue #5B7FFF
  writePNG(`${dir}/${active}`)
  console.log(`✓ ${normal}, ${active}`)
})

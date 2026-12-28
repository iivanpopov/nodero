import { mkdir, readFile, rm, stat, writeFile } from "node:fs/promises"
import { createRequire } from "node:module"
import path from "node:path"

const require = createRequire(import.meta.url)
const webRoot = path.resolve(import.meta.dirname, "..")
const force = process.argv.includes("--force")

const COLLECTIONS = [
  { id: "logos", pkg: "@iconify-json/logos/icons.json", defaultSize: 256 },
  { id: "hugeicons", pkg: "@iconify-json/hugeicons/icons.json", defaultSize: 24 },
]

const CONCURRENCY = 64

const isUpToDate = async (srcPath, indexPath) => {
  if (force) return false
  try {
    const [srcStat, idxStat] = await Promise.all([stat(srcPath), stat(indexPath)])
    return idxStat.mtimeMs >= srcStat.mtimeMs
  } catch {
    return false
  }
}

const resolveIcon = (data, name, depth = 0) => {
  if (depth > 4) return null
  const icon = data.icons[name]
  if (icon) return icon
  const alias = data.aliases?.[name]
  if (!alias) return null
  const parent = resolveIcon(data, alias.parent, depth + 1)
  if (!parent) return null
  return { ...parent, ...alias }
}

const runPool = async (items, worker) => {
  let cursor = 0
  const next = async () => {
    if (cursor >= items.length) return
    const index = cursor
    cursor += 1
    await worker(items[index])
    await next()
  }
  await Promise.all(Array.from({ length: Math.min(CONCURRENCY, items.length) }, () => next()))
}

const buildCollection = async ({ id, pkg, defaultSize }) => {
  const srcPath = require.resolve(pkg, { paths: [webRoot] })
  const outDir = path.join(webRoot, "static/icons", id)
  const indexPath = path.join(outDir, "index.json")

  if (await isUpToDate(srcPath, indexPath)) {
    console.log(`${id} icons are up to date`)
    return
  }

  const data = JSON.parse(await readFile(srcPath, "utf8"))
  const defaultWidth = data.width ?? defaultSize
  const defaultHeight = data.height ?? defaultSize

  await rm(outDir, { recursive: true, force: true })
  await mkdir(outDir, { recursive: true })

  const names = [...Object.keys(data.icons), ...Object.keys(data.aliases ?? {})]
    .filter((name) => /^[a-z0-9-]+$/.test(name))
    .toSorted()

  const uniqueNames = [...new Set(names)]

  await runPool(uniqueNames, async (name) => {
    const icon = resolveIcon(data, name)
    if (!icon?.body) return
    const width = icon.width ?? defaultWidth
    const height = icon.height ?? defaultHeight
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}">${icon.body}</svg>`
    await writeFile(path.join(outDir, `${name}.svg`), svg)
  })

  await writeFile(indexPath, JSON.stringify(uniqueNames))
  console.log(`generated ${uniqueNames.length} ${id} SVGs and index.json`)
}

await Promise.all(COLLECTIONS.map((collection) => buildCollection(collection)))

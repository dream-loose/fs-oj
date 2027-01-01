import type { Tag } from '@/types'

export type TagGroup = 'algorithm' | 'source' | 'time'

/** 标签展示单元：来源按大赛/组别合并成一条，其余一个标签一条 */
export interface TagUnit {
  key: string
  label: string
  group: TagGroup
  tagIds: number[]
}

/** 来源大类的固定顺序：不细分年份，只看是哪场比赛的哪个组 */
export const SOURCE_ORDER = ['NOIP普及组', 'NOIP提高组', 'NOIP', 'CSP-S', 'CSP-J', 'FSOJ 原创']

/** tags 接口没有分类字段，按名称规则归类：纯年份算时间，比赛/原创算来源，其余算算法 */
export function tagGroupOf(name: string): TagGroup {
  const n = name.trim()
  if (/^\d{4}$/.test(n)) return 'time'
  if (/NOIP|CSP|NOI|CTS|CTSC|APIO|USACO|IOI|ISIJ|省选|原创/.test(n)) return 'source'
  return 'algorithm'
}

/** 来源统一到组别，不再带年份：NOIP普及组 / NOIP提高组 / NOIP / CSP-S / CSP-J */
export function sourceLabel(name: string): string {
  const n = name.trim()
  if (/CSP[\s-]?S/i.test(n)) return 'CSP-S'
  if (/CSP[\s-]?J/i.test(n)) return 'CSP-J'
  if (/NOIP/i.test(n)) {
    if (/普及/.test(n)) return 'NOIP普及组'
    if (/提高/.test(n)) return 'NOIP提高组'
    return 'NOIP'
  }
  if (/原创/.test(n)) return 'FSOJ 原创'
  return n
}

/** 把标签数组合成展示单元：来源同组并成一条，封面顺序按输入顺序 */
export function buildUnits(tags: Tag[]): TagUnit[] {
  const map = new Map<string, TagUnit>()
  tags.forEach((t) => {
    const g = tagGroupOf(t.name)
    const label = g === 'source' ? sourceLabel(t.name) : t.name
    const key = g === 'source' ? 'src:' + label : 'tag:' + t.id
    const cur = map.get(key)
    if (cur) cur.tagIds.push(t.id)
    else map.set(key, { key, label, group: g, tagIds: [t.id] })
  })
  return [...map.values()]
}

/** 已选 id 聚合成展示单元：整组选中只显示一条来源，组内只选了个别标签就按原标签显示 */
export function aggregateSelected(tags: Tag[], ids: number[]): TagUnit[] {
  const set = new Set(ids)
  if (!set.size) return []
  const out = buildUnits(tags).filter((u) =>
    u.tagIds.length > 1 ? u.tagIds.every((id) => set.has(id)) : set.has(u.tagIds[0])
  )
  const covered = new Set<number>()
  out.forEach((u) => u.tagIds.forEach((id) => covered.add(id)))
  tags.forEach((t) => {
    if (set.has(t.id) && !covered.has(t.id)) {
      out.push({ key: 'tag:' + t.id, label: t.name, group: tagGroupOf(t.name), tagIds: [t.id] })
      covered.add(t.id)
    }
  })
  const idx = (u: TagUnit) => (u.group === 'source' ? SOURCE_ORDER.indexOf(u.label) : 100)
  return out.sort((a, b) => {
    const d = idx(a) - idx(b)
    return d !== 0 ? d : a.label.localeCompare(b.label)
  })
}

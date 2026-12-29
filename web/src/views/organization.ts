export interface OrgItem {
  id: string
  name: string
  sortOrder: number
  version: number
}
export interface DepartmentNode extends OrgItem {
  parentId: string | null
  children?: DepartmentNode[]
}
export interface Position extends OrgItem {
  code: string
}
export interface UserPositions {
  positionIds: string[]
  version: number
}
export function validOrder(value: number) {
  return Number.isInteger(value) && value >= 0 && value <= 9999
}
export function validCode(value: string) {
  return /^[A-Za-z0-9_-]{1,64}$/.test(value)
}
export function parentOptions(
  nodes: DepartmentNode[],
  excluded?: string,
): DepartmentNode[] {
  return nodes
    .filter((node) => node.id !== excluded)
    .map((node) => ({
      ...node,
      children: node.children && parentOptions(node.children, excluded),
    }))
}

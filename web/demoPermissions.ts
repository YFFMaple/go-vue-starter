import { permissionNames, type Role, type User } from './src/api/models'

export function demoPermissions(user: User, roles: Role[]) {
  if (!user.status) return []
  const entries = new Map<
    string,
    { scopes: Set<string>; departmentIds: Set<string> }
  >()
  for (const role of roles) {
    if (!user.roleIds.includes(role.id)) continue
    for (const { permission, scope } of role.grants) {
      const entry = entries.get(permission) ?? {
        scopes: new Set<string>(),
        departmentIds: new Set<string>(),
      }
      entries.set(permission, entry)
      entry.scopes.add(scope)
      if (scope === 'CUSTOM') {
        for (const id of role.departmentIds ?? []) entry.departmentIds.add(id)
      }
    }
  }
  return Array.from(entries, ([permission, { scopes, departmentIds }]) => ({
    permission,
    name:
      permission === 'system:user:permissions'
        ? '查看用户权限'
        : (permissionNames[permission] ?? '其他业务权限'),
    scopes: scopes.has('ALL') ? ['ALL'] : [...scopes],
    departmentIds: scopes.has('ALL') ? [] : [...departmentIds],
  }))
}

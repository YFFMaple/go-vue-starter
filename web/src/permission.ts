import { ref, watchEffect, type ObjectDirective } from 'vue'
import { useSession } from './store/session'

const bindings = new WeakMap<
  HTMLElement,
  { update: (code: string) => void; stop: () => void }
>()

export const vPermission: ObjectDirective<HTMLElement, string> = {
  beforeMount(el, { value }) {
    const auth = useSession()
    const code = ref(value)
    const display = el.style.display
    const stop = watchEffect(() => {
      el.style.display = code.value && auth.can(code.value) ? display : 'none'
    })
    bindings.set(el, {
      update: (value) => {
        code.value = value
      },
      stop,
    })
  },
  updated(el, { value }) {
    bindings.get(el)?.update(value)
  },
  beforeUnmount(el) {
    bindings.get(el)?.stop()
    bindings.delete(el)
  },
}

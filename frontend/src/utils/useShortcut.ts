import { toValue, type MaybeRefOrGetter } from 'vue'
import { onKeyStroke, useThrottleFn } from '@vueuse/core'

const TYPING_TAGS = new Set(['INPUT', 'TEXTAREA', 'SELECT'])

export interface ShortcutOptions {
  /**
   * 为真时不响应，例如弹窗打开、非当前窗口。
   *
   * 每次按键都会重新求值，因此 prop 必须传 getter 或 `toRef(props, 'xxx')`，
   * 直接传 `props.xxx` 只会传入调用瞬间的布尔快照，后续变化不会生效。
   */
  disabled?: MaybeRefOrGetter<boolean>
  /** 焦点在输入框、文本域或可编辑区域时忽略，默认 true */
  ignoreWhenTyping?: boolean
  /** 节流间隔（毫秒），方向键等高频按键使用 */
  throttle?: number
  /**
   * 匹配依据：`key`（默认）按字符匹配，如 `'ArrowLeft'`、`' '`；
   * `code` 按物理键位匹配，如 `'Digit1'`、`'KeyS'`，不受键盘布局和 Shift 影响。
   */
  matchBy?: 'key' | 'code'
}

/**
 * 注册键盘快捷键，组件卸载或作用域销毁时自动解绑。
 *
 * 只负责监听、焦点守卫与节流；是否响应的业务判断通过 `disabled` 传入。
 * 按键比较不区分大小写，`' '` 表示空格，`'Escape'`、`'ArrowLeft'` 等取自 `KeyboardEvent.key`。
 * 带修饰键的组合（如 Alt+1）需在 handler 内自行判断 `event.altKey`。
 */
export function useShortcut(
  keys: MaybeRefOrGetter<string | string[]>,
  handler: (e: KeyboardEvent) => void,
  options: ShortcutOptions = {},
): () => void {
  const { disabled, ignoreWhenTyping = true, throttle, matchBy = 'key' } = options
  const run = throttle ? useThrottleFn(handler, throttle) : handler

  const isHit = (e: KeyboardEvent) => {
    const expected = toValue(keys)
    const actual = (matchBy === 'code' ? e.code : e.key).toLowerCase()
    return Array.isArray(expected)
      ? expected.some((item) => item.toLowerCase() === actual)
      : expected.toLowerCase() === actual
  }

  return onKeyStroke(isHit, (e) => {
    if (disabled && toValue(disabled)) {
      return
    }
    if (ignoreWhenTyping) {
      const el = e.target as HTMLElement | null
      if (el && (TYPING_TAGS.has(el.tagName) || el.isContentEditable)) {
        return
      }
    }
    run(e)
  })
}

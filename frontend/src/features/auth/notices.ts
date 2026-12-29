const PASSWORD_CHANGED_KEY = 'askep.password-changed'

export function markPasswordChanged() {
  if (typeof window === 'undefined') return
  try {
    window.sessionStorage.setItem(PASSWORD_CHANGED_KEY, '1')
  } catch {
    return
  }
}

export function consumePasswordChangedNotice(): boolean {
  if (typeof window === 'undefined') return false
  try {
    const value = window.sessionStorage.getItem(PASSWORD_CHANGED_KEY) === '1'
    window.sessionStorage.removeItem(PASSWORD_CHANGED_KEY)
    return value
  } catch {
    return false
  }
}

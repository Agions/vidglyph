import { ref } from 'vue'

export interface ConfirmOptions {
  title: string
  message: string
  confirmText?: string
  cancelText?: string
  variant?: 'default' | 'danger' | 'warning'
}

interface ConfirmState extends ConfirmOptions {
  isOpen: boolean
  resolve: ((accepted: boolean) => void) | null
}

const state = ref<ConfirmState>({
  isOpen: false,
  title: '',
  message: '',
  confirmText: '确定',
  cancelText: '取消',
  variant: 'default',
  resolve: null,
})

export function useConfirm() {
  function confirm(options: ConfirmOptions): Promise<boolean> {
    if (state.value.resolve) {
      state.value.resolve(false)
    }
    return new Promise<boolean>((resolve) => {
      state.value = {
        isOpen: true,
        title: options.title,
        message: options.message,
        confirmText: options.confirmText ?? '确定',
        cancelText: options.cancelText ?? '取消',
        variant: options.variant ?? 'default',
        resolve,
      }
    })
  }

  function settle(accepted: boolean) {
    const resolver = state.value.resolve
    state.value = {
      ...state.value,
      isOpen: false,
      resolve: null,
    }
    resolver?.(accepted)
  }

  return {
    state,
    confirm,
    accept: () => settle(true),
    cancel: () => settle(false),
  }
}

import { ref } from 'vue'
import { useRouter } from 'vue-router'

import { useCheckoutStore } from '@/store/checkout'

/**
 * Owns pay-on-delivery checkout: acknowledging the terms and confirming the
 * order for members or submitting it for approval for non-members.
 */
export function useDeliveryCheckout() {
  const router = useRouter()
  const checkoutStore = useCheckoutStore()

  const acknowledged = ref(false)
  const isSubmitting = ref(false)

  function isOrderGone(error: unknown) {
    const status = (error as { response?: { status?: number } }).response?.status
    return status === 404 || status === 409
  }

  /** Confirms the order; if it expired/cancelled, creates a new one and retries once. */
  async function confirmWithRetry() {
    try {
      await checkoutStore.confirmPayOnDelivery()
      return
    } catch (error: unknown) {
      if (!isOrderGone(error)) throw error
      const order = await checkoutStore.createPendingOrder()
      if (!order) throw error
    }
    await checkoutStore.confirmPayOnDelivery()
  }

  async function submit() {
    if (isSubmitting.value || !acknowledged.value) return

    isSubmitting.value = true
    checkoutStore.paymentError = null

    try {
      await confirmWithRetry()
      router.push({ path: '/checkout/confirmation', query: { order_id: checkoutStore.order_id } })
    } catch {
      checkoutStore.paymentError = 'Unable to place order.'
    } finally {
      isSubmitting.value = false
    }
  }

  return {
    acknowledged,
    isSubmitting,
    submit,
  }
}

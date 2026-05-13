import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface CartItem {
  dishId: number
  dishName: string
  dishImage: string
  specName: string
  extras: string
  quantity: number
  unitPrice: number
}

export const useCartStore = defineStore('cart', () => {
  const items = ref<CartItem[]>([])
  const orderType = ref(1) // 1堂食 2外卖 3自提
  const tableNo = ref('')
  const remark = ref('')

  const totalCount = computed(() => items.value.reduce((sum, item) => sum + item.quantity, 0))
  const totalAmount = computed(() => items.value.reduce((sum, item) => sum + item.unitPrice * item.quantity, 0))

  function addItem(item: Omit<CartItem, 'quantity'>, qty = 1) {
    const existing = items.value.find(
      i => i.dishId === item.dishId && i.specName === item.specName && i.extras === item.extras
    )
    if (existing) {
      existing.quantity += qty
    } else {
      items.value.push({ ...item, quantity: qty })
    }
    saveToStorage()
  }

  function removeItem(index: number) {
    items.value.splice(index, 1)
    saveToStorage()
  }

  function updateQuantity(index: number, qty: number) {
    if (qty <= 0) {
      items.value.splice(index, 1)
    } else {
      items.value[index].quantity = qty
    }
    saveToStorage()
  }

  function clearCart() {
    items.value = []
    orderType.value = 1
    tableNo.value = ''
    remark.value = ''
    saveToStorage()
  }

  function saveToStorage() {
    uni.setStorageSync('cart', {
      items: items.value,
      orderType: orderType.value,
      tableNo: tableNo.value,
      remark: remark.value,
    })
  }

  function loadFromStorage() {
    const data = uni.getStorageSync('cart')
    if (data) {
      items.value = data.items || []
      orderType.value = data.orderType || 1
      tableNo.value = data.tableNo || ''
      remark.value = data.remark || ''
    }
  }

  // 初始化时加载
  loadFromStorage()

  return {
    items, orderType, tableNo, remark,
    totalCount, totalAmount,
    addItem, removeItem, updateQuantity, clearCart, loadFromStorage,
  }
})

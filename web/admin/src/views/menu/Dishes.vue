<template>
  <div class="dishes-page">
    <div class="page-header">
      <h2 class="page-title">菜品管理</h2>
      <button class="btn-primary" @click="showAddDish">
        <el-icon><Plus /></el-icon> 新增菜品
      </button>
    </div>

    <div class="tab-buttons" style="margin-bottom: 16px">
      <button
        :class="['tab-btn', { active: activeTab === 'order' }]"
        @click="activeTab = 'order'"
      >点餐</button>
      <button
        :class="['tab-btn', { active: activeTab === 'dishes' }]"
        @click="activeTab = 'dishes'"
      >菜品管理</button>
      <button
        :class="['tab-btn', { active: activeTab === 'categories' }]"
        @click="activeTab = 'categories'"
      >分类管理</button>
    </div>

    <!-- 点餐 Tab -->
    <div v-if="activeTab === 'order'">
      <div class="filter-row">
        <span class="filter-label">分类</span>
        <div class="tab-buttons">
          <button
            :class="['tab-btn', { active: orderQuery.category_id === '' }]"
            @click="orderQuery.category_id = ''; loadOrderDishes()"
          >全部</button>
          <button
            v-for="c in categories"
            :key="c.id"
            :class="['tab-btn', { active: orderQuery.category_id === String(c.id) }]"
            @click="orderQuery.category_id = String(c.id); loadOrderDishes()"
          >{{ c.name }}</button>
        </div>
      </div>

        <el-row :gutter="16">
          <el-col :span="18">
            <div class="dish-grid">
              <div v-for="dish in orderDishes" :key="dish.id" class="dish-card" @click="addToCart(dish)">
                <div class="dish-img">
                  <img v-if="dish.image" :src="dish.image" />
                  <div v-else class="dish-placeholder">{{ dish.name.charAt(0) }}</div>
                </div>
                <div class="dish-info">
                  <div class="dish-name">{{ dish.name }}</div>
                  <div class="dish-price">¥{{ dish.base_price?.toFixed(2) }}</div>
                </div>
              </div>
              <div v-if="orderDishes.length === 0" style="padding: 40px; text-align: center; color: #909399; width: 100%">
                暂无菜品
              </div>
            </div>
          </el-col>
          <el-col :span="6">
            <el-card shadow="never" class="cart-card">
              <template #header>
                <div style="display: flex; justify-content: space-between; align-items: center">
                  <span>已选菜品</span>
                  <el-button type="danger" link size="small" @click="cart = []" v-if="cart.length">清空</el-button>
                </div>
              </template>
              <div v-if="cart.length === 0" style="text-align: center; color: #909399; padding: 20px 0">未选择菜品</div>
              <div v-for="(item, idx) in cart" :key="idx" class="cart-item">
                <div style="flex: 1">
                  <div style="font-size: 14px">{{ item.name }}</div>
                  <div style="font-size: 12px; color: #909399">¥{{ item.price?.toFixed(2) }}</div>
                </div>
                <el-input-number v-model="item.quantity" :min="1" size="small" style="width: 100px" />
                <el-button type="danger" link size="small" @click="cart.splice(idx, 1)">删除</el-button>
              </div>
              <div v-if="cart.length > 0" style="margin-top: 16px; border-top: 1px solid #eee; padding-top: 12px">
                <div style="display: flex; justify-content: space-between; margin-bottom: 12px">
                  <span style="font-weight: 600">合计</span>
                  <span style="font-weight: 600; color: #e6a23c; font-size: 16px">¥{{ cartTotal.toFixed(2) }}</span>
                </div>
                <el-select v-model="orderForm.order_type" style="width: 100%; margin-bottom: 8px">
                  <el-option label="堂食" :value="1" />
                  <el-option label="外卖" :value="2" />
                  <el-option label="自提" :value="3" />
                </el-select>
                <el-select
                  v-if="orderForm.order_type === 1"
                  v-model="orderForm.table_no"
                  placeholder="选择桌号"
                  filterable
                  style="width: 100%; margin-bottom: 8px"
                >
                  <el-option
                    v-for="t in tables"
                    :key="t.id"
                    :label="t.table_no + (t.area ? ' (' + t.area + ')' : '')"
                    :value="t.table_no"
                    :disabled="t.status === 1"
                  >
                    <span>{{ t.table_no }}</span>
                    <span v-if="t.area" style="color: #909399; margin-left: 8px">{{ t.area }}</span>
                    <span v-if="t.status === 1" style="color: #f56c6c; margin-left: 8px; font-size: 12px">用餐中</span>
                    <span v-else-if="t.status === 2" style="color: #e6a23c; margin-left: 8px; font-size: 12px">已预订</span>
                  </el-option>
                </el-select>
                <el-input v-else v-model="orderForm.table_no" placeholder="桌号/地址（可选）" style="margin-bottom: 8px" />
                <el-input v-model="orderForm.remark" placeholder="备注" type="textarea" :rows="2" style="margin-bottom: 8px" />
                <el-button type="primary" style="width: 100%" :loading="orderSubmitting" @click="submitOrder">下单</el-button>
              </div>
            </el-card>
          </el-col>
        </el-row>
      </el-tab-pane>

    <!-- 菜品管理 Tab -->
    <div v-if="activeTab === 'dishes'">
      <div class="filter-row">
        <span class="filter-label">分类</span>
        <div class="tab-buttons">
          <button
            :class="['tab-btn', { active: query.category_id === '' }]"
            @click="query.category_id = ''; loadDishes()"
          >全部</button>
          <button
            v-for="c in categories"
            :key="c.id"
            :class="['tab-btn', { active: query.category_id === String(c.id) }]"
            @click="query.category_id = String(c.id); loadDishes()"
          >{{ c.name }}</button>
        </div>
        <span class="filter-label" style="margin-left: 16px">状态</span>
        <div class="tab-buttons">
          <button
            :class="['tab-btn', { active: query.status === '' }]"
            @click="query.status = ''; loadDishes()"
          >全部</button>
          <button
            :class="['tab-btn', { active: query.status === '1' }]"
            @click="query.status = '1'; loadDishes()"
          >上架</button>
          <button
            :class="['tab-btn', { active: query.status === '0' }]"
            @click="query.status = '0'; loadDishes()"
          >下架</button>
        </div>
      </div>

        <el-table :data="dishes" v-loading="loading" stripe>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="name" label="菜品名称" width="150" />
          <el-table-column prop="category.name" label="分类" width="100" />
          <el-table-column prop="base_price" label="价格" width="100">
            <template #default="{ row }">¥{{ row.base_price?.toFixed(2) }}</template>
          </el-table-column>
          <el-table-column prop="dish_type" label="类型" width="80">
            <template #default="{ row }">
              <el-tag :type="row.dish_type === 2 ? 'warning' : ''" size="small">
                {{ row.dish_type === 2 ? '套餐' : '单品' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="sales_count" label="销量" width="80" />
          <el-table-column prop="status" label="状态" width="80">
            <template #default="{ row }">
              <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="toggleStatus(row)" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200">
            <template #default="{ row }">
              <el-button size="small" @click="showEditDish(row)">编辑</el-button>
              <el-popconfirm title="确定删除？" @confirm="handleDeleteDish(row.id)">
                <template #reference>
                  <el-button size="small" type="danger">删除</el-button>
                </template>
              </el-popconfirm>
            </template>
          </el-table-column>
        </el-table>

        <el-pagination
          v-model:current-page="query.page"
          v-model:page-size="query.page_size"
          :total="total"
          layout="total, prev, pager, next"
          style="margin-top: 16px"
          @current-change="loadDishes"
        />
      </el-tab-pane>

    <!-- 分类管理 Tab -->
    <div v-if="activeTab === 'categories'">
      <div class="filter-row">
        <div style="flex: 1"></div>
        <button class="btn-primary" @click="showAddCategory">
          <el-icon><Plus /></el-icon> 新增分类
        </button>
      </div>

        <el-table :data="categories" v-loading="catLoading" stripe>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="name" label="分类名称" />
          <el-table-column prop="sort" label="排序" width="80" />
          <el-table-column prop="status" label="状态" width="80">
            <template #default="{ row }">
              <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
                {{ row.status === 1 ? '启用' : '禁用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200">
            <template #default="{ row }">
              <el-button size="small" @click="showEditCategory(row)">编辑</el-button>
              <el-popconfirm title="确定删除？" @confirm="handleDeleteCategory(row.id)">
                <template #reference>
                  <el-button size="small" type="danger">删除</el-button>
                </template>
              </el-popconfirm>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>
  </div>

    <!-- 菜品新增/编辑弹窗 -->
    <el-dialog v-model="dishDialogVisible" :title="isEditDish ? '编辑菜品' : '新增菜品'" width="600">
      <el-form ref="dishFormRef" :model="dishForm" :rules="dishRules" label-width="80px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="dishForm.name" />
        </el-form-item>
        <el-form-item label="分类" prop="category_id">
          <el-select v-model="dishForm.category_id" placeholder="选择分类">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="价格" prop="base_price">
          <el-input-number v-model="dishForm.base_price" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="类型">
          <el-radio-group v-model="dishForm.dish_type">
            <el-radio :value="1">单品</el-radio>
            <el-radio :value="2">套餐</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="dishForm.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="图片">
          <div style="display: flex; gap: 12px; align-items: flex-start; width: 100%">
            <div style="position: relative">
              <el-upload
                :action="uploadUrl"
                :headers="getUploadHeaders()"
                name="file"
                :show-file-list="false"
                accept="image/*"
                :on-success="handleUploadSuccess"
                :before-upload="beforeUpload"
              >
                <div v-if="dishForm.image" class="upload-preview">
                  <img :src="dishForm.image" />
                  <div class="upload-overlay">
                    <el-icon><Plus /></el-icon>
                  </div>
                </div>
                <div v-else class="upload-placeholder">
                  <el-icon><Plus /></el-icon>
                  <span>上传图片</span>
                </div>
              </el-upload>
              <el-button
                v-if="dishForm.image"
                type="danger"
                circle
                size="small"
                class="upload-delete"
                @click="dishForm.image = ''"
              >
                <el-icon><Close /></el-icon>
              </el-button>
            </div>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dishDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleDishSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 分类新增/编辑弹窗 -->
    <el-dialog v-model="catDialogVisible" :title="isEditCategory ? '编辑分类' : '新增分类'" width="400">
      <el-form :model="catForm" label-width="60px">
        <el-form-item label="名称">
          <el-input v-model="catForm.name" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="catForm.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="catDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCategorySubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Close } from '@element-plus/icons-vue'
import {
  getDishes, createDish, updateDish, deleteDish,
  getCategories, createCategory, updateCategory, deleteCategory,
} from '@/api/menu'
import { createOrder, getTables } from '@/api/order'

const activeTab = ref('order')

// 上传相关
const uploadUrl = '/api/menu/upload'
const getUploadHeaders = () => ({ Authorization: `Bearer ${localStorage.getItem('token') || ''}` })
const beforeUpload = (file: File) => {
  if (!file.type.startsWith('image/')) {
    ElMessage.error('只能上传图片文件')
    return false
  }
  if (file.size > 10 * 1024 * 1024) {
    ElMessage.error('图片大小不能超过 10MB')
    return false
  }
  return true
}
const handleUploadSuccess = (res: any) => {
  const url = res?.url || res?.data?.url
  if (url) {
    dishForm.image = url
    ElMessage.success('上传成功')
  } else {
    ElMessage.error(res?.msg || '上传失败')
  }
}

// ========== 分类 ==========
const categories = ref<any[]>([])
const catLoading = ref(false)
const catDialogVisible = ref(false)
const isEditCategory = ref(false)
const catEditId = ref(0)
const catForm = reactive({ name: '', sort: 0 })

const loadCategories = async () => {
  try {
    categories.value = (await getCategories()) as any || []
  } catch {}
}

const showAddCategory = () => {
  isEditCategory.value = false
  catForm.name = ''
  catForm.sort = 0
  catDialogVisible.value = true
}

const showEditCategory = (row: any) => {
  isEditCategory.value = true
  catEditId.value = row.id
  catForm.name = row.name
  catForm.sort = row.sort
  catDialogVisible.value = true
}

const handleCategorySubmit = async () => {
  if (!catForm.name) {
    ElMessage.warning('请输入分类名称')
    return
  }
  if (isEditCategory.value) {
    await updateCategory(catEditId.value, { ...catForm })
  } else {
    await createCategory({ ...catForm })
  }
  ElMessage.success('操作成功')
  catDialogVisible.value = false
  loadCategories()
}

const handleDeleteCategory = async (id: number) => {
  await deleteCategory(id)
  ElMessage.success('已删除')
  loadCategories()
}

// ========== 菜品管理 ==========
const loading = ref(false)
const submitting = ref(false)
const dishDialogVisible = ref(false)
const isEditDish = ref(false)
const dishEditId = ref(0)
const dishes = ref<any[]>([])
const total = ref(0)

const query = reactive({
  category_id: '',
  status: '',
  page: 1,
  page_size: 10,
})

const dishForm = reactive({
  name: '',
  category_id: undefined as number | undefined,
  base_price: 0,
  dish_type: 1,
  description: '',
  image: '',
})

const dishRules = {
  name: [{ required: true, message: '请输入菜品名称', trigger: 'blur' }],
  category_id: [{ required: true, message: '请选择分类', trigger: 'change' }],
  base_price: [{ required: true, message: '请输入价格', trigger: 'blur' }],
}

const dishFormRef = ref()

const loadDishes = async () => {
  loading.value = true
  try {
    const params: any = { page: query.page, page_size: query.page_size }
    if (query.category_id !== '') params.category_id = Number(query.category_id)
    if (query.status !== '') params.status = Number(query.status)
    const res: any = await getDishes(params)
    dishes.value = res?.list || []
    total.value = res?.total || 0
  } finally {
    loading.value = false
  }
}

const showAddDish = () => {
  isEditDish.value = false
  dishEditId.value = 0
  Object.assign(dishForm, { name: '', category_id: undefined, base_price: 0, dish_type: 1, description: '', image: '' })
  dishDialogVisible.value = true
}

const showEditDish = (row: any) => {
  isEditDish.value = true
  dishEditId.value = row.id
  Object.assign(dishForm, {
    name: row.name,
    category_id: row.category_id,
    base_price: row.base_price,
    dish_type: row.dish_type,
    description: row.description,
    image: row.image,
  })
  dishDialogVisible.value = true
}

const handleDishSubmit = async () => {
  await dishFormRef.value?.validate()
  submitting.value = true
  try {
    if (isEditDish.value) {
      await updateDish(dishEditId.value, dishForm)
      ElMessage.success('更新成功')
    } else {
      await createDish(dishForm)
      ElMessage.success('创建成功')
    }
    dishDialogVisible.value = false
    loadDishes()
    loadOrderDishes()
  } finally {
    submitting.value = false
  }
}

const toggleStatus = async (row: any) => {
  try {
    await updateDish(row.id, { status: row.status })
    ElMessage.success('状态已更新')
  } catch {
    row.status = row.status === 1 ? 0 : 1
  }
}

const handleDeleteDish = async (id: number) => {
  await deleteDish(id)
  ElMessage.success('已删除')
  loadDishes()
  loadOrderDishes()
}

// ========== 点餐 ==========
const orderQuery = reactive({ category_id: '' })
const orderDishes = ref<any[]>([])
const tables = ref<any[]>([])
const cart = ref<{ id: number; name: string; price: number; quantity: number }[]>([])
const orderSubmitting = ref(false)
const orderForm = reactive({ table_no: '', remark: '', order_type: 1 })

const cartTotal = computed(() => cart.value.reduce((sum, item) => sum + item.price * item.quantity, 0))

const loadOrderDishes = async () => {
  try {
    const params: any = { page: 1, page_size: 200, status: 1 }
    if (orderQuery.category_id !== '') params.category_id = Number(orderQuery.category_id)
    const res: any = await getDishes(params)
    orderDishes.value = res?.list || []
  } catch {}
}

const addToCart = (dish: any) => {
  const existing = cart.value.find(item => item.id === dish.id)
  if (existing) {
    existing.quantity++
  } else {
    cart.value.push({ id: dish.id, name: dish.name, price: dish.base_price, quantity: 1 })
  }
}

const submitOrder = async () => {
  if (cart.value.length === 0) {
    ElMessage.warning('请先选择菜品')
    return
  }
  orderSubmitting.value = true
  try {
    await createOrder({
      order_type: orderForm.order_type,
      table_no: orderForm.table_no,
      remark: orderForm.remark,
      items: cart.value.map(item => ({
        dish_id: item.id,
        dish_name: item.name,
        quantity: item.quantity,
        unit_price: item.price,
        extras: '{}',
      })),
    })
    ElMessage.success('下单成功')
    cart.value = []
    orderForm.table_no = ''
    orderForm.remark = ''
  } catch {
    ElMessage.error('下单失败')
  } finally {
    orderSubmitting.value = false
  }
}

const loadTables = async () => {
  try {
    tables.value = (await getTables()) as any || []
  } catch {}
}

onMounted(() => {
  loadCategories()
  loadDishes()
  loadOrderDishes()
  loadTables()
})
</script>

<style scoped>
.dishes-page {
  min-height: 100%;
  background: #f7f8fa;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #1f2329;
}

.btn-primary {
  height: 32px;
  padding: 0 14px;
  background: #3370ff;
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.btn-primary:hover {
  background: #2860e1;
}

.tab-buttons {
  display: flex;
  background: #fff;
  border-radius: 8px;
  padding: 3px;
  border: 1px solid #e5e6e8;
}

.tab-btn {
  padding: 6px 16px;
  border: none;
  background: transparent;
  border-radius: 6px;
  font-size: 13px;
  color: #646a73;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
}

.tab-btn.active {
  background: #3370ff;
  color: #fff;
  font-weight: 500;
}

.tab-btn:hover:not(.active) {
  background: #f0f1f5;
}

.filter-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.filter-label {
  font-size: 13px;
  color: #8f959e;
  white-space: nowrap;
}

.table-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  padding: 16px;
}

.dish-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 16px;
}

.dish-card {
  background: #fff;
  border: 1.5px solid #e5e6e8;
  border-radius: 12px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.2s;
}

.dish-card:hover {
  border-color: #3370ff;
  box-shadow: 0 4px 12px rgba(51, 112, 255, 0.15);
}

.dish-img {
  height: 100px;
  background: #f5f7fa;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.dish-img img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.dish-placeholder {
  font-size: 32px;
  color: #c0c4cc;
}

.dish-info {
  padding: 8px 10px;
}

.dish-name {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dish-price {
  font-size: 14px;
  color: #e6a23c;
  font-weight: 600;
}

.cart-card {
  position: sticky;
  top: 0;
  border-radius: 12px;
  border: 1.5px solid #e5e6e8;
}

.cart-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
  border-bottom: 1px solid #f5f5f5;
}

.upload-preview {
  width: 100px;
  height: 100px;
  border-radius: 8px;
  overflow: hidden;
  position: relative;
  border: 1.5px solid #e5e6e8;
}

.upload-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.upload-preview .upload-overlay {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.2s;
  color: #fff;
  font-size: 20px;
}

.upload-preview:hover .upload-overlay {
  opacity: 1;
}

.upload-placeholder {
  width: 100px;
  height: 100px;
  border: 1.5px dashed #dcdfe6;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #8f959e;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.upload-placeholder:hover {
  border-color: #3370ff;
  color: #3370ff;
}

.upload-placeholder .el-icon {
  font-size: 24px;
  margin-bottom: 4px;
}

.upload-delete {
  position: absolute;
  top: -8px;
  right: -8px;
  z-index: 1;
}
</style>

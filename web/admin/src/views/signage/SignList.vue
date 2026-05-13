<template>
  <div class="signage-page">
    <div class="page-header">
      <h2 class="page-title">营销展板管理</h2>
      <span class="page-subtitle">管理大厅6块营销展板的展示内容</span>
    </div>

    <!-- 招牌卡片网格 -->
    <el-row :gutter="16">
      <el-col :span="8" v-for="sign in signs" :key="sign.id">
        <el-card class="sign-card" shadow="hover" @click="openEdit(sign)">
          <div class="sign-head">
            <div class="sign-name">{{ sign.name }}</div>
            <el-tag :type="sign.status === 1 ? 'success' : 'info'" size="small">
              {{ sign.status === 1 ? '启用' : '停用' }}
            </el-tag>
          </div>
          <div class="sign-info">
            <div class="info-item">
              <span class="label">位置</span>
              <span class="value">{{ sign.location || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">模板</span>
              <span class="value">{{ templateText(sign.template_type) }}</span>
            </div>
            <div class="info-item">
              <span class="label">刷新</span>
              <span class="value">{{ sign.refresh_interval }}秒</span>
            </div>
          </div>
          <div class="sign-preview" :class="sign.template_type">
            <div v-if="sign.template_type === 'image_carousel'" class="preview-icon">
              <el-icon size="32"><Picture /></el-icon>
              <span>图片轮播</span>
            </div>
            <div v-else-if="sign.template_type === 'text_image'" class="preview-icon">
              <el-icon size="32"><Document /></el-icon>
              <span>图文混排</span>
            </div>
            <div v-else class="preview-icon">
              <el-icon size="32"><Picture /></el-icon>
              <span>展示</span>
            </div>
          </div>
          <div class="sign-footer">
            <el-button type="primary" link @click.stop="openPreview(sign)">
              <el-icon><Monitor /></el-icon> 预览
            </el-button>
            <el-button type="primary" link @click.stop="openDisplay(sign)">
              <el-icon><FullScreen /></el-icon> 大屏
            </el-button>
            <el-button type="primary" link @click.stop="openEdit(sign)">
              <el-icon><Edit /></el-icon> 编辑内容
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 预览弹窗（单页图片） -->
    <el-dialog v-model="previewVisible" title="预览" width="640px" destroy-on-close>
      <div class="preview-container">
        <img v-if="previewImage" :src="previewImage" class="preview-img" />
        <div v-else class="preview-empty">暂无预览图</div>
      </div>
    </el-dialog>

    <!-- 编辑弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="`编辑招牌 - ${currentSign?.name}`"
      width="800px"
      destroy-on-close
    >
      <el-tabs v-model="activeTab">
        <!-- 基础信息 -->
        <el-tab-pane label="基础信息" name="basic">
          <el-form :model="signForm" label-width="100px" style="max-width: 500px">
            <el-form-item label="招牌名称">
              <el-input v-model="signForm.name" />
            </el-form-item>
            <el-form-item label="安装位置">
              <el-input v-model="signForm.location" />
            </el-form-item>
            <el-form-item label="展示模板">
              <el-select v-model="signForm.template_type" style="width: 100%">
                <el-option label="图片轮播" value="image_carousel" />
                <el-option label="图文混排" value="text_image" />
              </el-select>
            </el-form-item>
            <el-form-item label="刷新间隔(秒)">
              <el-input-number v-model="signForm.refresh_interval" :min="5" :max="300" />
            </el-form-item>
            <el-form-item label="状态">
              <el-switch v-model="signForm.status" :active-value="1" :inactive-value="0" />
            </el-form-item>
          </el-form>
          <div style="text-align: right; margin-top: 16px">
            <el-button type="primary" @click="saveSignInfo">保存</el-button>
          </div>
        </el-tab-pane>

        <!-- 内容管理（非菜单模板） -->
        <el-tab-pane label="内容管理" name="slides">
          <div class="slides-header">
            <el-button type="primary" size="small" @click="openSlideDialog()">
              <el-icon><Plus /></el-icon> 添加内容
            </el-button>
          </div>
          <el-table :data="slides" stripe size="small">
            <el-table-column label="排序" width="60" prop="sort" />
            <el-table-column label="标题" prop="title" min-width="120" />
            <el-table-column label="内容" prop="content" min-width="180" show-overflow-tooltip />
            <el-table-column label="图片" width="80">
              <template #default="{ row }">
                <el-image v-if="row.image_url" :src="row.image_url" style="width: 40px; height: 40px" fit="cover" />
                <span v-else>-</span>
              </template>
            </el-table-column>
            <el-table-column label="时长(秒)" width="80" prop="duration" />
            <el-table-column label="状态" width="70">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
                  {{ row.status === 1 ? '启用' : '停用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="130">
              <template #default="{ row }">
                <el-button type="primary" link size="small" @click="openSlideDialog(row)">编辑</el-button>
                <el-popconfirm title="确定删除?" @confirm="handleDeleteSlide(row.id)">
                  <template #reference>
                    <el-button type="danger" link size="small">删除</el-button>
                  </template>
                </el-popconfirm>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-dialog>

    <!-- 大屏全屏容器 -->
    <div v-if="displaySign" ref="fullscreenRef" class="fullscreen-container">
      <!-- 图片轮播 -->
      <div v-if="displaySign.template_type === 'image_carousel'" class="fs-carousel">
        <transition name="fade" mode="out-in">
          <div :key="displayIndex" class="fs-slide">
            <img v-if="currentDisplaySlide?.image_url" :src="currentDisplaySlide.image_url" class="fs-img" />
            <div v-if="currentDisplaySlide?.title || currentDisplaySlide?.content" class="fs-overlay">
              <h2 v-if="currentDisplaySlide.title">{{ currentDisplaySlide.title }}</h2>
              <p v-if="currentDisplaySlide.content">{{ currentDisplaySlide.content }}</p>
            </div>
          </div>
        </transition>
      </div>
      <!-- 图文混排 -->
      <div v-else-if="displaySign.template_type === 'text_image'" class="fs-text-image">
        <transition name="fade" mode="out-in">
          <div :key="displayIndex" class="fs-ti-slide">
            <div class="fs-text-side">
              <h1 v-if="currentDisplaySlide?.title">{{ currentDisplaySlide.title }}</h1>
              <p v-if="currentDisplaySlide?.content">{{ currentDisplaySlide.content }}</p>
            </div>
            <div class="fs-img-side">
              <img v-if="currentDisplaySlide?.image_url" :src="currentDisplaySlide.image_url" class="fs-side-img" />
            </div>
          </div>
        </transition>
      </div>
      <!-- 指示器 -->
      <div v-if="displaySlides.length > 1" class="fs-indicators">
        <span v-for="(_, idx) in displaySlides" :key="idx" class="fs-dot" :class="{ active: idx === displayIndex }" @click="displayIndex = idx" />
      </div>
    </div>

    <!-- 内容项编辑弹窗 -->
    <el-dialog
      v-model="slideDialogVisible"
      :title="slideForm.id ? '编辑内容' : '添加内容'"
      width="550px"
      destroy-on-close
    >
      <el-form :model="slideForm" label-width="80px">
        <el-form-item label="标题">
          <el-input v-model="slideForm.title" placeholder="如：今日特价" />
        </el-form-item>
        <el-form-item label="正文">
          <el-input v-model="slideForm.content" type="textarea" :rows="3" placeholder="详细描述内容" />
        </el-form-item>
        <el-form-item label="图片">
          <div class="upload-area">
            <el-upload
              :action="uploadUrl"
              :headers="uploadHeaders"
              name="file"
              :show-file-list="false"
              :on-success="handleUploadSuccess"
              accept="image/*"
            >
              <img v-if="slideForm.image_url" :src="slideForm.image_url" class="upload-preview" />
              <div v-else class="upload-placeholder">
                <el-icon size="28"><Plus /></el-icon>
                <span>点击上传图片</span>
              </div>
            </el-upload>
            <el-input v-model="slideForm.image_url" placeholder="或输入图片URL" style="margin-top: 8px" />
          </div>
        </el-form-item>
        <el-form-item label="链接">
          <el-input v-model="slideForm.link_url" placeholder="点击跳转的链接（可选）" />
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="展示时长">
              <el-input-number v-model="slideForm.duration" :min="3" :max="60" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="排序">
              <el-input-number v-model="slideForm.sort" :min="0" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="状态">
          <el-switch v-model="slideForm.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="slideDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveSlide">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Picture, Document, Monitor, Edit, Plus, FullScreen } from '@element-plus/icons-vue'
import { getSigns, updateSign, getSlides, createSlide, updateSlide, deleteSlide } from '@/api/signage'

interface Sign {
  id: number
  name: string
  location: string
  template_type: string
  category_id: number
  refresh_interval: number
  status: number
  slides?: Slide[]
}

interface Slide {
  id: number
  signage_id: number
  title: string
  content: string
  image_url: string
  link_url: string
  duration: number
  sort: number
  status: number
}

const signs = ref<Sign[]>([])
const slides = ref<Slide[]>([])
const dialogVisible = ref(false)
const slideDialogVisible = ref(false)
const previewVisible = ref(false)
const previewImage = ref('')
const activeTab = ref('basic')
const currentSign = ref<Sign | null>(null)

const uploadUrl = '/api/signage/upload'
const uploadHeaders = computed(() => {
  const token = localStorage.getItem('token') || ''
  return { Authorization: `Bearer ${token}` }
})

const signForm = reactive({
  name: '',
  location: '',
  template_type: 'image_carousel',
  category_id: 0,
  refresh_interval: 30,
  status: 1,
})

const slideForm = reactive({
  id: 0,
  title: '',
  content: '',
  image_url: '',
  link_url: '',
  duration: 5,
  sort: 0,
  status: 1,
})

const templateText = (type: string) => {
  const map: Record<string, string> = {
    image_carousel: '图片轮播',
    text_image: '图文混排',
    menu: '菜单展示',
  }
  return map[type] || type
}

const loadSigns = async () => {
  try {
    const res: any = await getSigns({ page: 1, page_size: 20 })
    signs.value = res?.list || []
  } catch {}
}

const loadSlides = async (signId: number) => {
  try {
    const res: any = await getSlides(signId)
    slides.value = res || []
  } catch {}
}

const openEdit = (sign: Sign) => {
  currentSign.value = sign
  Object.assign(signForm, {
    name: sign.name,
    location: sign.location,
    template_type: sign.template_type,
    category_id: sign.category_id,
    refresh_interval: sign.refresh_interval,
    status: sign.status,
  })
  activeTab.value = 'basic'
  if (sign.template_type !== 'menu') {
    loadSlides(sign.id)
  }
  dialogVisible.value = true
}

const saveSignInfo = async () => {
  if (!currentSign.value) return
  try {
    await updateSign(currentSign.value.id, { ...signForm })
    ElMessage.success('保存成功')
    dialogVisible.value = false
    loadSigns()
  } catch {}
}

const openSlideDialog = (slide?: Slide) => {
  if (slide) {
    Object.assign(slideForm, {
      id: slide.id,
      title: slide.title,
      content: slide.content,
      image_url: slide.image_url,
      link_url: slide.link_url,
      duration: slide.duration,
      sort: slide.sort,
      status: slide.status,
    })
  } else {
    Object.assign(slideForm, {
      id: 0, title: '', content: '', image_url: '', link_url: '',
      duration: 5, sort: slides.value.length + 1, status: 1,
    })
  }
  slideDialogVisible.value = true
}

const saveSlide = async () => {
  if (!currentSign.value) return
  try {
    if (slideForm.id) {
      await updateSlide(currentSign.value.id, slideForm.id, { ...slideForm })
    } else {
      await createSlide(currentSign.value.id, { ...slideForm })
    }
    ElMessage.success('保存成功')
    slideDialogVisible.value = false
    loadSlides(currentSign.value.id)
  } catch {}
}

const handleDeleteSlide = async (slideId: number) => {
  if (!currentSign.value) return
  try {
    await deleteSlide(currentSign.value.id, slideId)
    ElMessage.success('已删除')
    loadSlides(currentSign.value.id)
  } catch {}
}

const handleUploadSuccess = (res: any) => {
  const url = res?.url || res?.data?.url
  if (url) {
    slideForm.image_url = url
    ElMessage.success('上传成功')
  }
}

// 预览：显示单页图片
const openPreview = async (sign: Sign) => {
  try {
    const res: any = await getSlides(sign.id)
    const signSlides = (res || []).filter((s: Slide) => s.status === 1 && s.image_url)
    if (signSlides.length > 0) {
      previewImage.value = signSlides[0].image_url
    } else {
      previewImage.value = ''
    }
  } catch {
    previewImage.value = ''
  }
  previewVisible.value = true
}

// 大屏：一键全屏展示
const fullscreenRef = ref<HTMLElement>()
const displaySign = ref<Sign | null>(null)
const displaySlides = ref<any[]>([])
const displayIndex = ref(0)
let displayTimer: number | null = null

const currentDisplaySlide = computed(() => displaySlides.value[displayIndex.value] || null)

const openDisplay = async (sign: Sign) => {
  try {
    const res: any = await getSlides(sign.id)
    displaySlides.value = (res || []).filter((s: any) => s.status === 1)
    if (displaySlides.value.length === 0) {
      ElMessage.warning('该展板暂无启用的内容')
      return
    }
    displaySign.value = sign
    displayIndex.value = 0
    await nextTick()
    if (fullscreenRef.value) {
      fullscreenRef.value.requestFullscreen()
      startDisplayTimer()
      document.addEventListener('fullscreenchange', onDisplayFullscreenChange)
    }
  } catch {}
}

const startDisplayTimer = () => {
  stopDisplayTimer()
  const duration = currentDisplaySlide.value?.duration || displaySign.value?.refresh_interval || 5
  displayTimer = window.setTimeout(() => {
    displayIndex.value = (displayIndex.value + 1) % displaySlides.value.length
    startDisplayTimer()
  }, duration * 1000)
}

const stopDisplayTimer = () => {
  if (displayTimer) {
    clearTimeout(displayTimer)
    displayTimer = null
  }
}

const onDisplayFullscreenChange = () => {
  if (!document.fullscreenElement) {
    stopDisplayTimer()
    displaySign.value = null
    displaySlides.value = []
    document.removeEventListener('fullscreenchange', onDisplayFullscreenChange)
  }
}

onMounted(() => {
  loadSigns()
})
</script>

<style scoped>
.signage-page {
  min-height: 100%;
  background: #f7f8fa;
}

.page-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
}

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #1f2329;
}

.page-subtitle {
  font-size: 13px;
  color: #8f959e;
}

.sign-card {
  margin-bottom: 16px;
  cursor: pointer;
  transition: all 0.2s;
  border-radius: 12px;
  border: 1.5px solid #e5e6e8;
}

.sign-card:hover {
  border-color: #3370ff;
  box-shadow: 0 4px 12px rgba(51, 112, 255, 0.15);
}

.sign-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.sign-name {
  font-size: 16px;
  font-weight: 600;
  color: #1f2329;
}

.sign-info {
  margin-bottom: 12px;
}

.info-item {
  display: flex;
  align-items: center;
  padding: 4px 0;
  font-size: 13px;
}

.info-item .label {
  color: #8f959e;
  width: 50px;
}

.info-item .value {
  color: #1f2329;
}

.sign-preview {
  height: 80px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 12px;
}

.sign-preview.image_carousel {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.sign-preview.text_image {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.preview-icon {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  color: #fff;
  font-size: 13px;
}

.sign-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  border-top: 1px solid #e5e6e8;
  padding-top: 10px;
}

.slides-header {
  margin-bottom: 12px;
  display: flex;
  justify-content: flex-end;
}

.preview-container {
  text-align: center;
}

.preview-img {
  max-width: 100%;
  max-height: 70vh;
  object-fit: contain;
  border-radius: 8px;
}

.preview-empty {
  padding: 60px 0;
  color: var(--text-secondary);
  font-size: 14px;
}

.upload-area {
  width: 100%;
}

.upload-preview {
  width: 120px;
  height: 80px;
  object-fit: cover;
  border-radius: 4px;
  border: 1px solid #e5e6e8;
}

.upload-placeholder {
  width: 120px;
  height: 80px;
  border: 1px dashed #dcdfe6;
  border-radius: 4px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  color: #8f959e;
  font-size: 12px;
  cursor: pointer;
}

.upload-placeholder:hover {
  border-color: #3370ff;
  color: #3370ff;
}

/* 大屏全屏 */
.fullscreen-container {
  position: fixed;
  inset: 0;
  z-index: 9999;
  background: #000;
  display: none;
}

.fullscreen-container:fullscreen {
  display: block;
}

/* 图片轮播 */
.fs-carousel {
  width: 100%;
  height: 100%;
}

.fs-slide {
  width: 100%;
  height: 100%;
  position: relative;
}

.fs-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.fs-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 40px 60px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.7));
  color: #fff;
}

.fs-overlay h2 {
  font-size: 36px;
  margin-bottom: 12px;
}

.fs-overlay p {
  font-size: 20px;
  opacity: 0.9;
}

/* 图文混排 */
.fs-text-image {
  width: 100%;
  height: 100%;
}

.fs-ti-slide {
  width: 100%;
  height: 100%;
  display: flex;
}

.fs-text-side {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 60px;
  background: #fff;
}

.fs-text-side h1 {
  font-size: 42px;
  color: #1a1a2e;
  margin-bottom: 20px;
}

.fs-text-side p {
  font-size: 22px;
  color: #6b6b7b;
  line-height: 1.6;
}

.fs-img-side {
  flex: 1;
  overflow: hidden;
}

.fs-side-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

/* 指示器 */
.fs-indicators {
  position: absolute;
  bottom: 60px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  gap: 10px;
  z-index: 10;
}

.fs-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.4);
  cursor: pointer;
  transition: all 0.3s;
}

.fs-dot.active {
  background: #fff;
  transform: scale(1.3);
}

/* 过渡动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.6s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>

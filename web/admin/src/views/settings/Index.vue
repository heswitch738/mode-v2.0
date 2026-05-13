<template>
  <div class="settings-page">
    <div class="page-header">
      <h2 class="page-title">系统设置</h2>
    </div>

    <div class="tab-buttons">
      <button
        v-for="tab in tabs"
        :key="tab.name"
        :class="['tab-btn', { active: activeTab === tab.name }]"
        @click="activeTab = tab.name"
      >{{ tab.label }}</button>
    </div>

    <div class="table-card">
      <div v-if="activeTab === 'shop'">
        <el-tab-pane label="门店设置" name="shop">
          <el-form :model="shopForm" label-width="100px" style="max-width: 600px">
            <el-form-item label="门店名称">
              <el-input v-model="shopForm.name" />
            </el-form-item>
            <el-form-item label="门店地址">
              <el-input v-model="shopForm.address" />
            </el-form-item>
            <el-form-item label="联系电话">
              <el-input v-model="shopForm.phone" />
            </el-form-item>
            <el-form-item label="营业时间">
              <el-time-picker v-model="shopForm.openTime" placeholder="开门时间" />
              <span style="margin: 0 8px">至</span>
              <el-time-picker v-model="shopForm.closeTime" placeholder="关门时间" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveShop">保存</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="打印管理" name="print">
          <el-tabs v-model="printSubTab" type="border-card" style="max-width: 800px">
            <!-- 打印机管理 -->
            <el-tab-pane label="打印机管理" name="printers">
              <div style="margin-bottom: 12px">
                <el-button type="primary" size="small" @click="openPrinterDialog()">添加打印机</el-button>
              </div>
              <el-table :data="printers" stripe size="small">
                <el-table-column prop="name" label="名称" width="150" />
                <el-table-column prop="type" label="类型" width="120">
                  <template #default="{ row }">{{ printerTypeMap[row.type] || row.type }}</template>
                </el-table-column>
                <el-table-column prop="connection" label="连接方式" width="100">
                  <template #default="{ row }">{{ connectionMap[row.connection] || row.connection }}</template>
                </el-table-column>
                <el-table-column prop="ip" label="IP地址" width="140">
                  <template #default="{ row }">{{ row.connection === 'network' ? (row.ip || '-') : '-' }}</template>
                </el-table-column>
                <el-table-column label="默认" width="70">
                  <template #default="{ row }">
                    <el-tag v-if="row.isDefault" type="success" size="small">默认</el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="130">
                  <template #default="{ row, $index }">
                    <el-button type="primary" link size="small" @click="openPrinterDialog(row, $index)">编辑</el-button>
                    <el-button type="danger" link size="small" @click="removePrinter($index)">删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
              <div style="margin-top: 12px; text-align: right">
                <el-button type="primary" @click="savePrinters">保存</el-button>
              </div>
            </el-tab-pane>

            <!-- 票据模板 -->
            <el-tab-pane label="票据模板" name="template">
              <el-form :model="tplForm" label-width="100px" style="max-width: 600px">
                <el-form-item label="页眉文字">
                  <el-input v-model="tplForm.headerText" placeholder="门店名称" />
                </el-form-item>
                <el-form-item label="页脚文字">
                  <el-input v-model="tplForm.footerText" placeholder="谢谢惠顾，欢迎再来！" />
                </el-form-item>
                <el-divider content-position="left">显示字段</el-divider>
                <el-form-item label="桌号">
                  <el-switch v-model="tplForm.showTableNo" />
                </el-form-item>
                <el-form-item label="订单类型">
                  <el-switch v-model="tplForm.showOrderType" />
                </el-form-item>
                <el-form-item label="来源平台">
                  <el-switch v-model="tplForm.showPlatform" />
                </el-form-item>
                <el-form-item label="下单时间">
                  <el-switch v-model="tplForm.showTime" />
                </el-form-item>
                <el-form-item label="支付方式">
                  <el-switch v-model="tplForm.showPayChannel" />
                </el-form-item>
                <el-form-item label="备注">
                  <el-switch v-model="tplForm.showRemark" />
                </el-form-item>
                <el-divider content-position="left">样式</el-divider>
                <el-form-item label="字体大小">
                  <el-radio-group v-model="tplForm.fontSize">
                    <el-radio-button label="small">小</el-radio-button>
                    <el-radio-button label="medium">中</el-radio-button>
                    <el-radio-button label="large">大</el-radio-button>
                  </el-radio-group>
                </el-form-item>
                <el-form-item label="纸张宽度">
                  <el-select v-model="tplForm.paperWidth">
                    <el-option label="80mm" value="80mm" />
                    <el-option label="58mm" value="58mm" />
                  </el-select>
                </el-form-item>
                <el-form-item label="自动打印">
                  <el-switch v-model="tplForm.autoPrint" />
                </el-form-item>
                <el-form-item>
                  <el-button type="primary" @click="saveTemplate">保存</el-button>
                  <el-button @click="previewTemplate">预览</el-button>
                </el-form-item>
              </el-form>
            </el-tab-pane>
          </el-tabs>
        </el-tab-pane>

        <el-tab-pane label="支付渠道" name="payChannel">
          <div style="margin-bottom: 12px">
            <el-button type="primary" size="small" @click="openChannelDialog()">添加渠道</el-button>
          </div>
          <el-table :data="channelConfigs" stripe size="small" style="max-width: 900px">
            <el-table-column prop="channel" label="渠道" width="120">
              <template #default="{ row }">{{ channelNameMap[row.channel] || row.channel }}</template>
            </el-table-column>
            <el-table-column prop="app_id" label="AppID" width="180" />
            <el-table-column prop="mch_id" label="商户号" width="140" />
            <el-table-column prop="status" label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '启用' : '禁用' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="130">
              <template #default="{ row, $index }">
                <el-button type="primary" link size="small" @click="openChannelDialog(row, $index)">编辑</el-button>
                <el-button type="danger" link size="small" @click="removeChannel($index)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div style="margin-top: 12px; text-align: right; max-width: 900px">
            <el-button type="primary" @click="saveChannels">保存</el-button>
          </div>
        </el-tab-pane>

        <el-tab-pane label="外卖平台" name="delivery">
          <div style="margin-bottom: 12px">
            <el-button type="primary" size="small" @click="openPlatformDialog()">添加平台</el-button>
          </div>
          <el-table :data="platformConfigs" stripe size="small" style="max-width: 900px">
            <el-table-column prop="platform" label="平台" width="120">
              <template #default="{ row }">{{ platformNameMap[row.platform] || '未知' }}</template>
            </el-table-column>
            <el-table-column prop="app_key" label="App Key" width="180" />
            <el-table-column prop="shop_id" label="平台门店ID" width="150" />
            <el-table-column prop="status" label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '启用' : '禁用' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="130">
              <template #default="{ row, $index }">
                <el-button type="primary" link size="small" @click="openPlatformDialog(row, $index)">编辑</el-button>
                <el-button type="danger" link size="small" @click="removePlatform($index)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div style="margin-top: 12px; text-align: right; max-width: 900px">
            <el-button type="primary" @click="savePlatforms">保存</el-button>
          </div>
        </el-tab-pane>

        <el-tab-pane label="通知设置" name="notify">
          <el-form :model="notifyForm" label-width="100px" style="max-width: 600px">
            <el-form-item label="新订单提醒">
              <el-switch v-model="notifyForm.newOrder" />
            </el-form-item>
            <el-form-item label="库存预警">
              <el-switch v-model="notifyForm.stockWarning" />
            </el-form-item>
            <el-form-item label="声音提醒">
              <el-switch v-model="notifyForm.sound" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveNotify">保存</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </div>
    </div>

    <!-- 支付渠道编辑弹窗 -->
    <el-dialog v-model="channelDialogVisible" :title="channelEditIndex >= 0 ? '编辑支付渠道' : '添加支付渠道'" width="500px" destroy-on-close>
      <el-form :model="channelForm" label-width="90px">
        <el-form-item label="渠道">
          <el-select v-model="channelForm.channel" style="width: 100%" :disabled="channelEditIndex >= 0">
            <el-option label="微信支付" value="wechat" />
            <el-option label="支付宝" value="alipay" />
            <el-option label="银联" value="unionpay" />
            <el-option label="美团支付" value="meituan_pay" />
            <el-option label="抖音支付" value="douyin_pay" />
            <el-option label="京东支付" value="jd_pay" />
            <el-option label="Apple Pay" value="apple_pay" />
            <el-option label="现金" value="cash" />
          </el-select>
        </el-form-item>
        <el-form-item label="AppID">
          <el-input v-model="channelForm.app_id" placeholder="应用ID" />
        </el-form-item>
        <el-form-item label="AppSecret">
          <el-input v-model="channelForm.app_secret" type="password" show-password placeholder="应用密钥" />
        </el-form-item>
        <el-form-item label="商户号">
          <el-input v-model="channelForm.mch_id" placeholder="商户号" />
        </el-form-item>
        <el-form-item label="证书路径">
          <el-input v-model="channelForm.cert_path" placeholder="证书文件路径" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="channelForm.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="channelDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveChannel">确定</el-button>
      </template>
    </el-dialog>

    <!-- 外卖平台编辑弹窗 -->
    <el-dialog v-model="platformDialogVisible" :title="platformEditIndex >= 0 ? '编辑外卖平台' : '添加外卖平台'" width="500px" destroy-on-close>
      <el-form :model="platformForm" label-width="100px">
        <el-form-item label="平台">
          <el-select v-model="platformForm.platform" style="width: 100%" :disabled="platformEditIndex >= 0">
            <el-option label="美团" :value="1" />
            <el-option label="饿了么" :value="2" />
            <el-option label="抖音外卖" :value="3" />
            <el-option label="京东外卖" :value="4" />
            <el-option label="快手外卖" :value="5" />
            <el-option label="支付宝口碑" :value="6" />
          </el-select>
        </el-form-item>
        <el-form-item label="App Key">
          <el-input v-model="platformForm.app_key" placeholder="平台分配的 App Key" />
        </el-form-item>
        <el-form-item label="App Secret">
          <el-input v-model="platformForm.app_secret" type="password" show-password placeholder="平台分配的 App Secret" />
        </el-form-item>
        <el-form-item label="平台门店ID">
          <el-input v-model="platformForm.shop_id" placeholder="在平台上的门店ID" />
        </el-form-item>
        <el-form-item label="回调地址">
          <el-input v-model="platformForm.callback_url" placeholder="平台推送订单的回调地址" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="platformForm.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="platformDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="savePlatform">确定</el-button>
      </template>
    </el-dialog>

    <!-- 打印机编辑弹窗 -->
    <el-dialog v-model="printerDialogVisible" :title="printerEditIndex >= 0 ? '编辑打印机' : '添加打印机'" width="450px" destroy-on-close>
      <el-form :model="printerForm" label-width="90px">
        <el-form-item label="名称">
          <el-input v-model="printerForm.name" placeholder="打印机名称" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="printerForm.type" style="width: 100%">
            <el-option label="小票打印机" value="receipt" />
            <el-option label="标签打印机" value="label" />
            <el-option label="厨房打印机" value="kitchen" />
          </el-select>
        </el-form-item>
        <el-form-item label="连接方式">
          <el-select v-model="printerForm.connection" style="width: 100%">
            <el-option label="USB" value="usb" />
            <el-option label="网络" value="network" />
            <el-option label="蓝牙" value="bluetooth" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="printerForm.connection === 'network'" label="IP地址">
          <el-input v-model="printerForm.ip" placeholder="192.168.1.100" />
        </el-form-item>
        <el-form-item label="默认打印机">
          <el-switch v-model="printerForm.isDefault" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="printerDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="savePrinter">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getSetting, saveSetting } from '@/api/settings'
import { printReceiptPreview, buildTemplatePreviewData } from '@/utils/print'
import type { ReceiptTemplateConfig } from '@/utils/print'

const activeTab = ref('shop')
const printSubTab = ref('printers')

const tabs = [
  { label: '门店设置', name: 'shop' },
  { label: '打印管理', name: 'print' },
  { label: '支付渠道', name: 'pay' },
  { label: '外卖平台', name: 'platform' },
  { label: '通知设置', name: 'notify' },
]

const printerTypeMap: Record<string, string> = { receipt: '小票打印机', label: '标签打印机', kitchen: '厨房打印机' }
const connectionMap: Record<string, string> = { usb: 'USB', network: '网络', bluetooth: '蓝牙' }

// ===== 门店设置 =====
const shopForm = reactive({
  name: 'Mode 餐厅',
  address: '',
  phone: '',
  openTime: null,
  closeTime: null,
})

// ===== 打印机管理 =====
interface Printer {
  name: string
  type: string
  connection: string
  ip: string
  isDefault: boolean
}

const printers = ref<Printer[]>([])
const printerDialogVisible = ref(false)
const printerEditIndex = ref(-1)
const printerForm = reactive<Printer>({ name: '', type: 'receipt', connection: 'usb', ip: '', isDefault: false })

const openPrinterDialog = (row?: Printer, index?: number) => {
  if (row && index !== undefined) {
    printerEditIndex.value = index
    Object.assign(printerForm, row)
  } else {
    printerEditIndex.value = -1
    Object.assign(printerForm, { name: '', type: 'receipt', connection: 'usb', ip: '', isDefault: false })
  }
  printerDialogVisible.value = true
}

const savePrinter = () => {
  if (!printerForm.name.trim()) {
    ElMessage.warning('请输入打印机名称')
    return
  }
  const data: Printer = { ...printerForm }
  if (data.isDefault) {
    printers.value.forEach(p => (p.isDefault = false))
  }
  if (printerEditIndex.value >= 0) {
    printers.value.splice(printerEditIndex.value, 1, data)
  } else {
    printers.value.push(data)
  }
  printerDialogVisible.value = false
}

const removePrinter = (index: number) => {
  printers.value.splice(index, 1)
}

const savePrinters = async () => {
  try {
    await saveSetting('printers', printers.value)
    ElMessage.success('打印机配置已保存')
  } catch {}
}

// ===== 票据模板 =====
const tplForm = reactive({
  headerText: '',
  footerText: '谢谢惠顾，欢迎再来！',
  showTableNo: true,
  showOrderType: true,
  showPlatform: true,
  showTime: true,
  showPayChannel: true,
  showRemark: true,
  fontSize: 'medium' as 'small' | 'medium' | 'large',
  paperWidth: '80mm' as '58mm' | '80mm',
  autoPrint: true,
})

const saveTemplate = async () => {
  try {
    await saveSetting('receiptTemplate', { ...tplForm })
    ElMessage.success('票据模板已保存')
  } catch {}
}

const previewTemplate = () => {
  const config: ReceiptTemplateConfig = {
    headerText: tplForm.headerText,
    footerText: tplForm.footerText,
    showTableNo: tplForm.showTableNo,
    showOrderType: tplForm.showOrderType,
    showPlatform: tplForm.showPlatform,
    showTime: tplForm.showTime,
    showPayChannel: tplForm.showPayChannel,
    showRemark: tplForm.showRemark,
    fontSize: tplForm.fontSize,
    paperWidth: tplForm.paperWidth,
  }
  printReceiptPreview(buildTemplatePreviewData(), config)
}

// ===== 支付渠道管理 =====
const channelNameMap: Record<string, string> = {
  cash: '现金', wechat: '微信支付', alipay: '支付宝', unionpay: '银联',
  meituan_pay: '美团支付', douyin_pay: '抖音支付', jd_pay: '京东支付', apple_pay: 'Apple Pay',
}

interface ChannelConfig {
  id?: number
  channel: string
  app_id: string
  app_secret: string
  mch_id: string
  cert_path: string
  status: number
}

const channelConfigs = ref<ChannelConfig[]>([])
const channelDialogVisible = ref(false)
const channelEditIndex = ref(-1)
const channelForm = reactive<ChannelConfig>({
  channel: 'wechat',
  app_id: '',
  app_secret: '',
  mch_id: '',
  cert_path: '',
  status: 1,
})

const openChannelDialog = (row?: ChannelConfig, index?: number) => {
  if (row && index !== undefined) {
    channelEditIndex.value = index
    Object.assign(channelForm, row)
  } else {
    channelEditIndex.value = -1
    Object.assign(channelForm, { channel: 'wechat', app_id: '', app_secret: '', mch_id: '', cert_path: '', status: 1 })
  }
  channelDialogVisible.value = true
}

const saveChannel = () => {
  if (!channelForm.channel) {
    ElMessage.warning('请选择渠道')
    return
  }
  const data: ChannelConfig = { ...channelForm }
  if (channelEditIndex.value >= 0) {
    channelConfigs.value.splice(channelEditIndex.value, 1, data)
  } else {
    // 检查是否重复
    if (channelConfigs.value.some(c => c.channel === data.channel)) {
      ElMessage.warning('该渠道已存在')
      return
    }
    channelConfigs.value.push(data)
  }
  channelDialogVisible.value = false
}

const removeChannel = (index: number) => {
  channelConfigs.value.splice(index, 1)
}

const saveChannels = async () => {
  try {
    await saveSetting('payChannels', channelConfigs.value)
    ElMessage.success('支付渠道配置已保存')
  } catch {}
}

// ===== 外卖平台管理 =====
const platformNameMap: Record<number, string> = {
  1: '美团', 2: '饿了么', 3: '抖音外卖', 4: '京东外卖', 5: '快手外卖', 6: '支付宝口碑',
}

interface PlatformConfig {
  platform: number
  app_key: string
  app_secret: string
  shop_id: string
  callback_url: string
  status: number
}

const platformConfigs = ref<PlatformConfig[]>([])
const platformDialogVisible = ref(false)
const platformEditIndex = ref(-1)
const platformForm = reactive<PlatformConfig>({
  platform: 1,
  app_key: '',
  app_secret: '',
  shop_id: '',
  callback_url: '',
  status: 1,
})

const openPlatformDialog = (row?: PlatformConfig, index?: number) => {
  if (row && index !== undefined) {
    platformEditIndex.value = index
    Object.assign(platformForm, row)
  } else {
    platformEditIndex.value = -1
    Object.assign(platformForm, { platform: 1, app_key: '', app_secret: '', shop_id: '', callback_url: '', status: 1 })
  }
  platformDialogVisible.value = true
}

const savePlatform = () => {
  if (!platformForm.platform) {
    ElMessage.warning('请选择平台')
    return
  }
  const data: PlatformConfig = { ...platformForm }
  if (platformEditIndex.value >= 0) {
    platformConfigs.value.splice(platformEditIndex.value, 1, data)
  } else {
    if (platformConfigs.value.some(c => c.platform === data.platform)) {
      ElMessage.warning('该平台已存在')
      return
    }
    platformConfigs.value.push(data)
  }
  platformDialogVisible.value = false
}

const removePlatform = (index: number) => {
  platformConfigs.value.splice(index, 1)
}

const savePlatforms = async () => {
  try {
    await saveSetting('deliveryPlatforms', platformConfigs.value)
    ElMessage.success('外卖平台配置已保存')
  } catch {}
}

// ===== 通知设置 =====
const notifyForm = reactive({
  newOrder: true,
  stockWarning: true,
  sound: true,
})

// ===== 加载 =====
const loadSettings = async () => {
  try {
    const shop: any = await getSetting('shop')
    if (shop) Object.assign(shopForm, shop)
  } catch {}
  try {
    const list: any = await getSetting('printers')
    if (Array.isArray(list)) printers.value = list
  } catch {}
  try {
    const tpl: any = await getSetting('receiptTemplate')
    if (tpl) Object.assign(tplForm, tpl)
  } catch {}
  try {
    const channels: any = await getSetting('payChannels')
    if (Array.isArray(channels)) channelConfigs.value = channels
  } catch {}
  try {
    const platforms: any = await getSetting('deliveryPlatforms')
    if (Array.isArray(platforms)) platformConfigs.value = platforms
  } catch {}
  try {
    const notify: any = await getSetting('notify')
    if (notify) Object.assign(notifyForm, notify)
  } catch {}
}

const saveShop = async () => {
  try {
    await saveSetting('shop', { ...shopForm })
    ElMessage.success('门店设置已保存')
  } catch {}
}

const saveNotify = async () => {
  try {
    await saveSetting('notify', { ...notifyForm })
    ElMessage.success('通知设置已保存')
  } catch {}
}

onMounted(() => {
  loadSettings()
})
</script>

<style scoped>
.settings-page {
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

.tab-buttons {
  display: flex;
  background: #fff;
  border-radius: 8px;
  padding: 3px;
  border: 1px solid #e5e6e8;
  margin-bottom: 16px;
  width: fit-content;
}

.tab-btn {
  padding: 5px 16px;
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

.table-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  padding: 20px;
}
</style>

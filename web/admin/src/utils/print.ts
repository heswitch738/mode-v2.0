export interface ReceiptItem {
  name: string
  spec?: string
  quantity: number
  unitPrice: number
  subtotal: number
}

export interface ReceiptData {
  shopName: string
  orderNo: string
  tableNo?: string
  orderType: string
  platform?: string
  createdAt: string
  items: ReceiptItem[]
  totalAmount: number
  payChannel?: string
  remark?: string
}

export interface ReceiptTemplateConfig {
  headerText?: string
  footerText?: string
  showTableNo?: boolean
  showOrderType?: boolean
  showPlatform?: boolean
  showTime?: boolean
  showPayChannel?: boolean
  showRemark?: boolean
  fontSize?: 'small' | 'medium' | 'large'
  paperWidth?: '58mm' | '80mm'
}

export interface TablePrintOptions {
  title: string
  columns: Array<{ label: string; width?: string }>
  rows: Array<Record<string, any>>
  orientation?: 'portrait' | 'landscape'
}

const payChannelMap: Record<string, string> = {
  cash: '现金',
  wechat: '微信',
  alipay: '支付宝',
  unionpay: '银联',
  meituan_pay: '美团支付',
  douyin_pay: '抖音支付',
  jd_pay: '京东支付',
  apple_pay: 'Apple Pay',
}

function buildReceiptHtml(data: ReceiptData, tpl?: ReceiptTemplateConfig): string {
  const cfg: Required<ReceiptTemplateConfig> = {
    headerText: tpl?.headerText || data.shopName,
    footerText: tpl?.footerText || '谢谢惠顾，欢迎再来！',
    showTableNo: tpl?.showTableNo ?? true,
    showOrderType: tpl?.showOrderType ?? true,
    showPlatform: tpl?.showPlatform ?? true,
    showTime: tpl?.showTime ?? true,
    showPayChannel: tpl?.showPayChannel ?? true,
    showRemark: tpl?.showRemark ?? true,
    fontSize: tpl?.fontSize || 'medium',
    paperWidth: tpl?.paperWidth || '80mm',
  }
  const fontSizeMap = { small: '11px', medium: '12px', large: '14px' }
  const baseFontSize = fontSizeMap[cfg.fontSize]
  const bodyWidth = cfg.paperWidth === '58mm' ? '220px' : '300px'
  const itemRows = data.items
    .map(
      (item) => `
    <tr>
      <td class="item-name">${item.name}${item.spec ? `<br><span class="spec">[${item.spec}]</span>` : ''}</td>
      <td class="num">${item.quantity}</td>
      <td class="num">${item.unitPrice.toFixed(2)}</td>
      <td class="num">${item.subtotal.toFixed(2)}</td>
    </tr>`
    )
    .join('')

  return `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>小票 - ${data.orderNo}</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body { font-family: 'Courier New', monospace; font-size: ${baseFontSize}; width: ${bodyWidth}; margin: 0 auto; padding: 10px 0; }
  .header { text-align: center; border-bottom: 1px dashed #000; padding-bottom: 8px; margin-bottom: 8px; }
  .shop-name { font-size: 18px; font-weight: bold; }
  .info { margin-bottom: 8px; border-bottom: 1px dashed #000; padding-bottom: 8px; }
  .info-row { display: flex; justify-content: space-between; line-height: 1.8; }
  table { width: 100%; border-collapse: collapse; margin-bottom: 8px; }
  th { text-align: left; border-bottom: 1px dashed #000; padding: 4px 0; font-weight: normal; }
  td { padding: 4px 0; vertical-align: top; }
  .item-name { width: 45%; }
  .spec { font-size: 10px; color: #666; }
  .num { width: 18%; text-align: right; }
  .total { border-top: 1px dashed #000; padding-top: 8px; margin-top: 4px; }
  .total-row { display: flex; justify-content: space-between; font-size: 14px; font-weight: bold; line-height: 2; }
  .footer { text-align: center; border-top: 1px dashed #000; padding-top: 8px; margin-top: 8px; font-size: 11px; }
  .remark { margin: 4px 0; padding: 4px; background: #f5f5f5; font-size: 11px; }
  @media print {
    body { width: ${cfg.paperWidth}; }
    @page { margin: 0; size: ${cfg.paperWidth} auto; }
  }
</style>
</head>
<body>
  <div class="header">
    <div class="shop-name">${cfg.headerText}</div>
  </div>
  <div class="info">
    <div class="info-row"><span>订单号</span><span>${data.orderNo}</span></div>
    ${cfg.showOrderType ? `<div class="info-row"><span>类  型</span><span>${data.orderType}</span></div>` : ''}
    ${cfg.showPlatform && data.platform ? `<div class="info-row"><span>平  台</span><span>${data.platform}</span></div>` : ''}
    ${cfg.showTableNo && data.tableNo ? `<div class="info-row"><span>桌  号</span><span>${data.tableNo}</span></div>` : ''}
    ${cfg.showTime ? `<div class="info-row"><span>时  间</span><span>${data.createdAt}</span></div>` : ''}
  </div>
  <table>
    <thead>
      <tr>
        <th class="item-name">菜品</th>
        <th class="num">数量</th>
        <th class="num">单价</th>
        <th class="num">小计</th>
      </tr>
    </thead>
    <tbody>${itemRows}</tbody>
  </table>
  <div class="total">
    <div class="total-row"><span>合  计</span><span>¥${data.totalAmount.toFixed(2)}</span></div>
    ${cfg.showPayChannel && data.payChannel ? `<div class="info-row"><span>支付方式</span><span>${payChannelMap[data.payChannel] || data.payChannel}</span></div>` : ''}
  </div>
  ${cfg.showRemark && data.remark ? `<div class="remark">备注：${data.remark}</div>` : ''}
  <div class="footer">${cfg.footerText}</div>
</body>
</html>`
}

function buildTableHtml(options: TablePrintOptions): string {
  const headerCells = options.columns.map((col) => `<th style="${col.width ? `width:${col.width}` : ''}">${col.label}</th>`).join('')
  const bodyRows = options.rows
    .map(
      (row) =>
        `<tr>${options.columns.map((col) => `<td>${row[col.label] ?? '-'}</td>`).join('')}</tr>`
    )
    .join('')
  const today = new Date().toLocaleDateString('zh-CN')

  return `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>${options.title}</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body { font-family: 'PingFang SC', '苹方', 'Microsoft YaHei', sans-serif; font-size: 12px; padding: 20px; }
  .title { text-align: center; font-size: 18px; font-weight: bold; margin-bottom: 4px; }
  .date { text-align: center; color: #666; margin-bottom: 16px; font-size: 12px; }
  table { width: 100%; border-collapse: collapse; }
  th, td { border: 1px solid #333; padding: 6px 8px; text-align: left; }
  th { background: #f0f0f0; font-weight: bold; }
  tr:nth-child(even) { background: #fafafa; }
  @media print {
    @page { margin: 10mm; ${options.orientation === 'landscape' ? 'size: landscape;' : ''} }
    th { background: #eee !important; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  }
</style>
</head>
<body>
  <div class="title">${options.title}</div>
  <div class="date">${today}</div>
  <table>
    <thead><tr>${headerCells}</tr></thead>
    <tbody>${bodyRows}</tbody>
  </table>
</body>
</html>`
}

export function printReceipt(data: ReceiptData, tpl?: ReceiptTemplateConfig): void {
  const html = buildReceiptHtml(data, tpl)
  const win = window.open('', '_blank', 'width=400,height=600')
  if (!win) return
  win.document.write(html)
  win.document.close()
  win.onload = () => {
    win.print()
  }
}

export function printReceiptPreview(data: ReceiptData, tpl?: ReceiptTemplateConfig): Promise<boolean> {
  return new Promise((resolve) => {
    const html = buildReceiptHtml(data, tpl)
    const container = document.createElement('div')
    container.className = 'print-preview-overlay'
    container.innerHTML = `
      <div class="print-preview-mask"></div>
      <div class="print-preview-dialog">
        <div class="print-preview-header">
          <span>打印预览</span>
          <button class="print-preview-close">&times;</button>
        </div>
        <div class="print-preview-body">
          <iframe class="print-preview-iframe" frameborder="0"></iframe>
        </div>
        <div class="print-preview-footer">
          <button class="print-preview-btn print-preview-cancel">取消</button>
          <button class="print-preview-btn print-preview-confirm">打印</button>
        </div>
      </div>`

    const style = document.createElement('style')
    style.textContent = `
      .print-preview-overlay { position: fixed; inset: 0; z-index: 9999; display: flex; align-items: center; justify-content: center; }
      .print-preview-mask { position: absolute; inset: 0; background: rgba(0,0,0,0.5); }
      .print-preview-dialog { position: relative; background: #fff; border-radius: 8px; box-shadow: 0 4px 24px rgba(0,0,0,0.2); display: flex; flex-direction: column; width: 400px; max-height: 80vh; }
      .print-preview-header { display: flex; justify-content: space-between; align-items: center; padding: 12px 16px; border-bottom: 1px solid #eee; font-size: 16px; font-weight: bold; }
      .print-preview-close { background: none; border: none; font-size: 24px; cursor: pointer; color: #999; line-height: 1; }
      .print-preview-body { flex: 1; overflow: auto; padding: 16px; display: flex; justify-content: center; }
      .print-preview-iframe { width: 320px; min-height: 500px; background: #fff; }
      .print-preview-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 12px 16px; border-top: 1px solid #eee; }
      .print-preview-btn { padding: 8px 24px; border-radius: 4px; border: 1px solid #dcdfe6; cursor: pointer; font-size: 14px; }
      .print-preview-cancel { background: #fff; color: #606266; }
      .print-preview-confirm { background: #409eff; color: #fff; border-color: #409eff; }`

    document.head.appendChild(style)
    document.body.appendChild(container)

    const iframe = container.querySelector('.print-preview-iframe') as HTMLIFrameElement
    const iframeDoc = iframe.contentDocument || iframe.contentWindow?.document
    if (iframeDoc) {
      iframeDoc.open()
      iframeDoc.write(html)
      iframeDoc.close()
    }

    const cleanup = (result: boolean) => {
      container.remove()
      style.remove()
      resolve(result)
    }

    container.querySelector('.print-preview-close')?.addEventListener('click', () => cleanup(false))
    container.querySelector('.print-preview-cancel')?.addEventListener('click', () => cleanup(false))
    container.querySelector('.print-preview-confirm')?.addEventListener('click', () => {
      iframe.contentWindow?.print()
      cleanup(true)
    })
  })
}

export function printTable(options: TablePrintOptions): void {
  const html = buildTableHtml(options)
  const win = window.open('', '_blank', 'width=900,height=700')
  if (!win) return
  win.document.write(html)
  win.document.close()
  win.onload = () => {
    win.print()
  }
}

export function buildTemplatePreviewData(): ReceiptData {
  return {
    shopName: 'Mode 餐厅',
    orderNo: 'ORD20260513120000001',
    tableNo: 'A1',
    orderType: '堂食',
    createdAt: '2026-05-13 12:00:00',
    items: [
      { name: '宫保鸡丁', spec: '大份', quantity: 1, unitPrice: 38, subtotal: 38 },
      { name: '米饭', quantity: 2, unitPrice: 3, subtotal: 6 },
      { name: '酸辣汤', quantity: 1, unitPrice: 18, subtotal: 18 },
    ],
    totalAmount: 62,
    payChannel: 'wechat',
    remark: '不要辣',
  }
}

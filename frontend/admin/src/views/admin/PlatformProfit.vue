<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminPlatformProfitOverview } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import ComplianceGuardWrapper from '@/components/ComplianceGuardWrapper.vue'

const report = ref<AdminPlatformProfitOverview | null>(null)
const range = ref('7d')
const loading = ref(false)
const error = ref('')
const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'

const rows = computed(() => report.value?.currency_rows ?? [])
const totals = computed(() => rows.value.reduce((out, row) => ({
  paidOrders: out.paidOrders + row.paid_orders,
  orders: out.orders + row.orders_total,
  costUnknown: out.costUnknown + row.product_cost_unknown_orders,
  feeUnknown: out.feeUnknown + row.payment_fee_unknown_orders,
}), { paidOrders: 0, orders: 0, costUnknown: 0, feeUnknown: 0 }))

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const response = await adminAPI.getPlatformProfitOverview({ range: range.value, tz: timezone })
    report.value = response.data.data as AdminPlatformProfitOverview
  } catch (err: any) {
    report.value = null
    error.value = err?.message || '利润报表加载失败，请稍后重试。'
  } finally {
    loading.value = false
  }
}

const amount = (value?: string | null, currency = '') => {
  if (value == null) return '待核实'
  const number = Number(value)
  if (!Number.isFinite(number)) return '待核实'
  if (!/^[A-Z]{3}$/.test(currency)) return `${number.toFixed(2)} ${currency || '币种待核实'}`
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency, maximumFractionDigits: 2 }).format(number)
  } catch {
    return `${number.toFixed(2)} ${currency}`
  }
}

onMounted(load)
</script>

<template>
  <ComplianceGuardWrapper>
    <div class="space-y-6">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 class="text-2xl font-semibold">平台利润总览</h1>
          <p class="mt-1 text-sm text-muted-foreground">主站与代理渠道统一统计，按币种分开核算。此页面只读，不会写入任何财务账本。</p>
        </div>
        <div class="flex items-center gap-2">
          <Select v-model="range">
            <SelectTrigger class="w-36"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="today">今天</SelectItem>
              <SelectItem value="7d">最近 7 天</SelectItem>
              <SelectItem value="30d">最近 30 天</SelectItem>
            </SelectContent>
          </Select>
          <Button size="sm" :disabled="loading" @click="load">
            <RefreshCw class="mr-2 size-4" :class="{ 'animate-spin': loading }" />刷新
          </Button>
        </div>
      </div>

      <div v-if="error" class="rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive">{{ error }}</div>

      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <Card>
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">订单总数</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : totals.orders }}</div></CardContent>
        </Card>
        <Card>
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">已支付订单</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : totals.paidOrders }}</div></CardContent>
        </Card>
        <Card>
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">成本未知订单</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : totals.costUnknown }}</div></CardContent>
        </Card>
        <Card>
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">手续费待核实订单</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : totals.feeUnknown }}</div></CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>分币种经营数据</CardTitle>
          <p class="text-sm text-muted-foreground">收入、退款、商品成本、支付手续费估算及代理分销差价。不同币种不合并。</p>
        </CardHeader>
        <CardContent>
          <div class="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>币种</TableHead>
                  <TableHead class="text-right">已支付订单</TableHead>
                  <TableHead class="text-right">实收金额</TableHead>
                  <TableHead class="text-right">退款金额</TableHead>
                  <TableHead class="text-right">商品成本</TableHead>
                  <TableHead class="text-right">支付手续费估算</TableHead>
                  <TableHead class="text-right">代理分销差价</TableHead>
                  <TableHead class="text-right">平台贡献额</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="!rows.length">
                  <TableCell colspan="8" class="py-10 text-center text-muted-foreground">{{ loading ? '正在加载…' : '当前时间范围暂无数据' }}</TableCell>
                </TableRow>
                <TableRow v-for="row in rows" :key="row.currency">
                  <TableCell class="font-medium">{{ row.currency }}</TableCell>
                  <TableCell class="text-right font-mono">{{ row.paid_orders }}</TableCell>
                  <TableCell class="text-right font-mono">{{ amount(row.gross_paid_amount, row.currency) }}</TableCell>
                  <TableCell class="text-right font-mono">{{ amount(row.refunded_amount, row.currency) }}</TableCell>
                  <TableCell class="text-right font-mono">
                    {{ amount(row.product_cost_amount, row.currency) }}
                    <div class="text-xs text-muted-foreground">已覆盖 {{ row.product_cost_covered_orders }} / 未知 {{ row.product_cost_unknown_orders }}</div>
                  </TableCell>
                  <TableCell class="text-right font-mono">
                    {{ amount(row.payment_fee_estimate_amount, row.currency) }}
                    <div class="text-xs text-muted-foreground">待核实 {{ row.payment_fee_unknown_orders }}</div>
                  </TableCell>
                  <TableCell class="text-right font-mono">{{ amount(row.reseller_margin_amount, row.currency) }}</TableCell>
                  <TableCell class="text-right font-mono font-semibold">
                    {{ row.contribution_complete ? amount(row.contribution_amount, row.currency) : '暂不计算' }}
                    <div v-if="!row.contribution_complete" class="mt-1 text-xs font-normal text-muted-foreground">
                      {{ Number(row.refunded_amount) > 0 ? '存在退款，商品成本冲回尚未核实' : '商品成本或支付手续费数据不完整' }}
                    </div>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <p class="text-xs text-muted-foreground">说明：成本或手续费覆盖不完整时，不展示平台贡献额。该指标不是会计净利润，尚未扣除税费、人工、汇兑及其他运营开支。时间范围按 {{ timezone }} 计算。</p>
    </div>
  </ComplianceGuardWrapper>
</template>

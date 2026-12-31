<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminProductProfitRanking } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import ComplianceGuardWrapper from '@/components/ComplianceGuardWrapper.vue'

const report = ref<AdminProductProfitRanking | null>(null)
const range = ref('7d')
const limit = ref('20')
const loading = ref(false)
const error = ref('')
const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
const rows = computed(() => report.value?.items ?? [])
const totals = computed(() => rows.value.reduce((out, row) => ({
  quantity: out.quantity + row.quantity,
  orders: out.orders + row.orders,
  unknown: out.unknown + row.unknown_cost_lines,
}), { quantity: 0, orders: 0, unknown: 0 }))

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const response = await adminAPI.getProductProfitRanking({ range: range.value, tz: timezone, limit: Number(limit.value) })
    report.value = response.data.data as AdminProductProfitRanking
  } catch (err: any) {
    report.value = null
    error.value = err?.message || '商品利润排行加载失败，请稍后重试。'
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
          <h1 class="text-2xl font-semibold">商品利润排行榜</h1>
          <p class="mt-1 text-sm text-muted-foreground">按商品、SKU 和币种统计已支付订单。使用订单历史成本快照，只读分析，不会写入财务账本。</p>
        </div>
        <div class="flex items-center gap-2">
          <Select v-model="range">
            <SelectTrigger class="w-32"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="today">今天</SelectItem>
              <SelectItem value="7d">最近 7 天</SelectItem>
              <SelectItem value="30d">最近 30 天</SelectItem>
            </SelectContent>
          </Select>
          <Select v-model="limit">
            <SelectTrigger class="w-28"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="10">前 10 名</SelectItem>
              <SelectItem value="20">前 20 名</SelectItem>
              <SelectItem value="50">前 50 名</SelectItem>
              <SelectItem value="100">前 100 名</SelectItem>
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
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">榜单商品/SKU 数</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : rows.length }}</div></CardContent>
        </Card>
        <Card>
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">涉及订单数（分组累计）</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : totals.orders }}</div></CardContent>
        </Card>
        <Card>
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">销售数量（分组累计）</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : totals.quantity }}</div></CardContent>
        </Card>
        <Card>
          <CardHeader class="pb-2"><CardTitle class="text-xs font-medium text-muted-foreground">成本未知商品行</CardTitle></CardHeader>
          <CardContent><div class="font-mono text-2xl font-semibold">{{ loading ? '—' : totals.unknown }}</div></CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>商品 / SKU 毛利润排行</CardTitle>
          <p class="text-sm text-muted-foreground">按商品毛利润从高到低排序；不同币种分别展示，不做汇率折算。成本不完整的行不展示毛利润。</p>
        </CardHeader>
        <CardContent>
          <div class="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>排名</TableHead>
                  <TableHead>商品 ID</TableHead>
                  <TableHead>SKU ID</TableHead>
                  <TableHead>币种</TableHead>
                  <TableHead class="text-right">订单数</TableHead>
                  <TableHead class="text-right">销售数量</TableHead>
                  <TableHead class="text-right">销售额</TableHead>
                  <TableHead class="text-right">历史成本</TableHead>
                  <TableHead class="text-right">商品毛利润</TableHead>
                  <TableHead class="text-right">成本异常行</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="!rows.length">
                  <TableCell colspan="10" class="py-10 text-center text-muted-foreground">{{ loading ? '正在加载…' : '当前时间范围暂无数据' }}</TableCell>
                </TableRow>
                <TableRow v-for="(row, index) in rows" :key="`${row.product_id}-${row.sku_id}-${row.currency}`">
                  <TableCell class="font-mono">{{ index + 1 }}</TableCell>
                  <TableCell class="font-medium">{{ row.product_id }}</TableCell>
                  <TableCell class="font-mono">{{ row.sku_id || '默认 SKU' }}</TableCell>
                  <TableCell>{{ row.currency }}</TableCell>
                  <TableCell class="text-right font-mono">{{ row.orders }}</TableCell>
                  <TableCell class="text-right font-mono">{{ row.quantity }}</TableCell>
                  <TableCell class="text-right font-mono">{{ amount(row.gross_revenue, row.currency) }}</TableCell>
                  <TableCell class="text-right font-mono">{{ amount(row.product_cost, row.currency) }}</TableCell>
                  <TableCell class="text-right font-mono font-semibold">{{ row.profit_complete ? amount(row.gross_profit, row.currency) : '待核实' }}</TableCell>
                  <TableCell class="text-right font-mono">{{ row.unknown_cost_lines }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <p class="text-xs text-muted-foreground">说明：商品毛利润 = 商品销售额 - 订单历史商品成本。当前未扣除支付手续费、代理分销差价、退款冲回、税费及运营开支，不等于平台净利润。统计时主子订单按主订单归集。</p>
    </div>
  </ComplianceGuardWrapper>
</template>

<template>
  <div>
    <a-row :gutter="16" style="margin-bottom: 24px">
      <a-col :span="4">
        <a-card>
          <a-statistic title="设备绑定" :value="stats.binding_count" />
        </a-card>
      </a-col>
      <a-col :span="4">
        <a-card>
          <a-statistic title="ACL 规则" :value="stats.rule_count" />
        </a-card>
      </a-col>
      <a-col :span="4">
        <a-card>
          <a-statistic title="转发规则" :value="stats.forward_count" />
        </a-card>
      </a-col>
      <a-col :span="4">
        <a-card>
          <a-statistic title="日志总量" :value="stats.log_count" />
        </a-card>
      </a-col>
      <a-col :span="4">
        <a-card>
          <a-statistic title="允许次数" :value="stats.permit_count" :value-style="{ color: '#3f8600' }" />
        </a-card>
      </a-col>
      <a-col :span="4">
        <a-card>
          <a-statistic title="拒绝次数" :value="stats.deny_count" :value-style="{ color: '#cf1322' }" />
        </a-card>
      </a-col>
    </a-row>

    <a-card title="最近审计日志">
      <a-table :data-source="stats.recent_logs" :columns="columns" :pagination="false" size="small" row-key="id">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'action'">
            <a-tag :color="record.action === 'PERMIT' ? 'green' : 'red'">{{ record.action }}</a-tag>
          </template>
          <template v-if="column.key === 'timestamp'">
            {{ new Date(record.timestamp).toLocaleString() }}
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../api'

const stats = ref({
  binding_count: 0,
  rule_count: 0,
  forward_count: 0,
  log_count: 0,
  permit_count: 0,
  deny_count: 0,
  recent_logs: [],
})

const columns = [
  { title: '时间', key: 'timestamp', dataIndex: 'timestamp' },
  { title: '源 MAC', dataIndex: 'src_mac' },
  { title: '源 IP', dataIndex: 'src_ip' },
  { title: '邮箱', dataIndex: 'src_email' },
  { title: '目的 IP', dataIndex: 'dst_ip' },
  { title: '目的端口', dataIndex: 'dst_port' },
  { title: '协议', dataIndex: 'proto' },
  { title: '动作', key: 'action', dataIndex: 'action' },
]

onMounted(async () => {
  const { data } = await api.get('/dashboard/stats')
  stats.value = data
})
</script>

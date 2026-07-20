<template>
  <div>
    <h2 style="margin-bottom: 16px">审计日志</h2>

    <a-form layout="inline" style="margin-bottom: 16px">
      <a-form-item label="源 MAC">
        <a-input v-model:value="filters.src_mac" placeholder="aa:bb:cc:dd:ee:ff" allow-clear style="width: 180px" />
      </a-form-item>
      <a-form-item label="动作">
        <a-select v-model:value="filters.action" placeholder="全部" allow-clear style="width: 120px">
          <a-select-option value="PERMIT">允许</a-select-option>
          <a-select-option value="DENY">拒绝</a-select-option>
        </a-select>
      </a-form-item>
      <a-form-item label="目的 IP">
        <a-input v-model:value="filters.dst_ip" placeholder="192.168.1.100" allow-clear style="width: 160px" />
      </a-form-item>
      <a-form-item>
        <a-button type="primary" @click="loadData">查询</a-button>
      </a-form-item>
    </a-form>

    <a-table :data-source="list" :columns="columns" :pagination="pagination" :loading="loading" row-key="id" @change="handlePageChange">
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'action'">
          <a-tag :color="record.action === 'PERMIT' ? 'green' : 'red'">{{ record.action }}</a-tag>
        </template>
        <template v-if="column.key === 'timestamp'">
          {{ new Date(record.timestamp).toLocaleString() }}
        </template>
      </template>
    </a-table>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import api from '../api'

const list = ref([])
const loading = ref(false)
const total = ref(0)
const filters = reactive({ src_mac: '', action: '', dst_ip: '' })
const pagination = reactive({ current: 1, pageSize: 50, total: 0, showSizeChanger: true })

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

async function loadData() {
  loading.value = true
  try {
    const params = {
      page: pagination.current,
      page_size: pagination.pageSize,
      ...filters,
    }
    Object.keys(params).forEach((k) => { if (!params[k]) delete params[k] })
    const { data } = await api.get('/logs', { params })
    list.value = data.items
    pagination.total = data.total
  } finally {
    loading.value = false
  }
}

function handlePageChange(pag) {
  pagination.current = pag.current
  pagination.pageSize = pag.pageSize
  loadData()
}

onMounted(loadData)
</script>

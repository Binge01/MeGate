<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between">
      <h2>分组管理</h2>
      <a-button type="primary" @click="showModal()">新增分组</a-button>
    </div>

    <a-table :data-source="list" :columns="columns" row-key="id" :loading="loading">
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'networks'">
          <template v-if="record.networks">
            <a-tag v-for="(n, i) in record.networks.split(',')" :key="i" style="margin-bottom: 4px">{{ n.trim() }}</a-tag>
          </template>
          <span v-else style="color: #999">未配置</span>
        </template>
        <template v-if="column.key === 'action'">
          <a-space>
            <a-button size="small" @click="showModal(record)">编辑</a-button>
            <a-popconfirm title="确认删除？" @confirm="handleDelete(record.id)">
              <a-button size="small" danger>删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>

    <a-modal v-model:open="modalVisible" :title="editId ? '编辑分组' : '新增分组'" @ok="handleSubmit" :confirm-loading="submitting">
      <a-form :model="form" layout="vertical">
        <a-form-item label="分组名称" required>
          <a-input v-model:value="form.name" placeholder="default" />
        </a-form-item>
        <a-form-item label="网络地址（IP 或 CIDR，多个用逗号分隔）">
          <a-input v-model:value="form.networks" placeholder="192.168.1.0/24,10.0.0.0/8" />
        </a-form-item>
        <a-form-item label="备注">
          <a-input v-model:value="form.remark" placeholder="分组说明" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { message } from 'ant-design-vue'
import api from '../api'

const list = ref([])
const loading = ref(false)
const modalVisible = ref(false)
const submitting = ref(false)
const editId = ref(null)

const columns = [
  { title: 'ID', dataIndex: 'id', width: 60 },
  { title: '分组名称', dataIndex: 'name' },
  { title: '网络地址', key: 'networks' },
  { title: '备注', dataIndex: 'remark' },
  { title: '操作', key: 'action', width: 150 },
]

const defaultForm = { name: '', networks: '', remark: '' }
const form = reactive({ ...defaultForm })

function showModal(record) {
  if (record) {
    editId.value = record.id
    Object.assign(form, record)
  } else {
    editId.value = null
    Object.assign(form, defaultForm)
  }
  modalVisible.value = true
}

async function handleSubmit() {
  submitting.value = true
  try {
    if (editId.value) {
      await api.put(`/groups/${editId.value}`, form)
      message.success('更新成功')
    } else {
      await api.post('/groups', form)
      message.success('创建成功')
    }
    modalVisible.value = false
    await loadData()
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id) {
  await api.delete(`/groups/${id}`)
  message.success('已删除')
  await loadData()
}

async function loadData() {
  loading.value = true
  try {
    const { data } = await api.get('/groups')
    list.value = data
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

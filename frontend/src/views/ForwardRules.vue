<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between">
      <h2>端口转发规则</h2>
      <a-button type="primary" @click="showModal()">新增转发</a-button>
    </div>

    <a-table :data-source="list" :columns="columns" row-key="id" :loading="loading">
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'status'">
          <a-tag :color="record.enabled ? 'green' : 'default'">{{ record.enabled ? '启用' : '禁用' }}</a-tag>
        </template>
        <template v-if="column.key === 'mapping'">
          {{ record.ext_ip }}:{{ record.ext_port }} → {{ record.int_ip }}:{{ record.int_port }}
        </template>
        <template v-if="column.key === 'ops'">
          <a-space>
            <a-button size="small" @click="showModal(record)">编辑</a-button>
            <a-popconfirm title="确认删除？" @confirm="handleDelete(record.id)">
              <a-button size="small" danger>删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>

    <a-modal v-model:open="modalVisible" :title="editId ? '编辑转发' : '新增转发'" @ok="handleSubmit" :confirm-loading="submitting" width="640px">
      <a-form :model="form" layout="vertical">
        <a-form-item label="名称" required>
          <a-input v-model:value="form.name" placeholder="Web服务" />
        </a-form-item>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item label="外部 IP" required>
              <a-input v-model:value="form.ext_ip" placeholder="10.0.0.1" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="外部端口" required>
              <a-input-number v-model:value="form.ext_port" :min="1" :max="65535" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item label="内部 IP" required>
              <a-input v-model:value="form.int_ip" placeholder="192.168.1.100" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="内部端口" required>
              <a-input-number v-model:value="form.int_port" :min="1" :max="65535" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item label="协议">
              <a-select v-model:value="form.proto">
                <a-select-option value="tcp">TCP</a-select-option>
                <a-select-option value="udp">UDP</a-select-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="启用">
              <a-switch v-model:checked="form.enabled" />
            </a-form-item>
          </a-col>
        </a-row>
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
  { title: '名称', dataIndex: 'name' },
  { title: '映射', key: 'mapping' },
  { title: '协议', dataIndex: 'proto' },
  { title: '状态', key: 'status' },
  { title: '操作', key: 'ops', width: 150 },
]

const defaultForm = { name: '', ext_ip: '', ext_port: null, int_ip: '', int_port: null, proto: 'tcp', enabled: true }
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
      await api.put(`/forward-rules/${editId.value}`, form)
      message.success('更新成功')
    } else {
      await api.post('/forward-rules', form)
      message.success('创建成功')
    }
    modalVisible.value = false
    await loadData()
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id) {
  await api.delete(`/forward-rules/${id}`)
  message.success('已删除')
  await loadData()
}

async function loadData() {
  loading.value = true
  try {
    const { data } = await api.get('/forward-rules')
    list.value = data
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

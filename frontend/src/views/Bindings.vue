<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between">
      <h2>设备绑定管理</h2>
      <a-button type="primary" @click="showModal()">新增绑定</a-button>
    </div>

    <a-table :data-source="list" :columns="columns" row-key="id" :loading="loading">
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'action_tag'">
          <a-tag :color="record.action === 'DROP' ? 'red' : 'green'">{{ record.action }}</a-tag>
        </template>
        <template v-if="column.key === 'online'">
          <a-space>
            <a-switch
              :checked="record.online"
              checked-children="上线"
              un-checked-children="离线"
              :loading="record._toggleLoading"
              @change="toggleOnline(record)"
            />
            <a-select
              :value="record.action"
              size="small"
              style="width: 90px"
              :loading="record._actionLoading"
              @change="(val) => setAction(record, val)"
            >
              <a-select-option value="ACCEPT">ACCEPT</a-select-option>
              <a-select-option value="DROP">DROP</a-select-option>
            </a-select>
          </a-space>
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

    <a-modal v-model:open="modalVisible" :title="editId ? '编辑绑定' : '新增绑定'" @ok="handleSubmit" :confirm-loading="submitting">
      <a-form :model="form" layout="vertical">
        <a-form-item label="MAC 地址" required :rules="[{ validator: validateMAC, trigger: 'blur' }]">
          <a-input v-model:value="form.mac" placeholder="aa:bb:cc:dd:ee:ff" />
        </a-form-item>
        <a-form-item label="用户名" required>
          <a-input v-model:value="form.username" placeholder="zhangsan" />
        </a-form-item>
        <a-form-item label="邮箱" required>
          <a-input v-model:value="form.email" placeholder="user@company.com" />
        </a-form-item>
        <a-form-item label="分组">
          <a-select v-model:value="form.group_name" placeholder="default" :options="groupOptions" />
        </a-form-item>
        <a-form-item label="绑定类型">
          <a-select v-model:value="form.bind_type">
            <a-select-option value="static">静态</a-select-option>
            <a-select-option value="dynamic">动态</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="已验证">
          <a-switch v-model:checked="form.verified" />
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
const groupOptions = ref([])
const loading = ref(false)
const modalVisible = ref(false)
const submitting = ref(false)
const editId = ref(null)

const columns = [
  { title: 'ID', dataIndex: 'id', width: 60 },
  { title: 'MAC 地址', dataIndex: 'mac' },
  { title: '用户名', dataIndex: 'username' },
  { title: '邮箱', dataIndex: 'email' },
  { title: '分组', dataIndex: 'group_name' },
  { title: '类型', dataIndex: 'bind_type' },
  { title: '动作', key: 'action_tag' },
  { title: '上下线', key: 'online', width: 220 },
  { title: '操作', key: 'action', width: 150 },
]

const defaultForm = { mac: '', username: '', email: '', group_name: 'default', bind_type: 'static', verified: false }
const form = reactive({ ...defaultForm })

function validateMAC(_rule, value) {
  if (!value) return Promise.reject('MAC 地址不能为空')
  if (!/^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$/.test(value)) {
    return Promise.reject('格式无效，请使用 aa:bb:cc:dd:ee:ff')
  }
  return Promise.resolve()
}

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
      await api.put(`/bindings/${editId.value}`, form)
      message.success('更新成功')
    } else {
      await api.post('/bindings', form)
      message.success('创建成功')
    }
    modalVisible.value = false
    await loadData()
  } finally {
    submitting.value = false
  }
}

async function toggleOnline(record) {
  record._toggleLoading = true
  try {
    const { data } = await api.post(`/bindings/${record.id}/online`)
    record.online = data.online
    message.success(data.message)
  } finally {
    record._toggleLoading = false
  }
}

async function setAction(record, action) {
  record._actionLoading = true
  try {
    const { data } = await api.put(`/bindings/${record.id}/action`, { action })
    record.action = data.action
    message.success(data.message)
  } finally {
    record._actionLoading = false
  }
}

async function handleDelete(id) {
  await api.delete(`/bindings/${id}`)
  message.success('已删除')
  await loadData()
}

async function loadData() {
  loading.value = true
  try {
    const [listRes, groupRes] = await Promise.all([api.get('/bindings'), api.get('/groups')])
    list.value = listRes.data
    groupOptions.value = groupRes.data.map(g => ({ label: g.name, value: g.name }))
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

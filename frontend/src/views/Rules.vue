<template>
  <div>
    <div style="margin-bottom: 16px; display: flex; justify-content: space-between">
      <h2>ACL 规则</h2>
      <a-button type="primary" @click="showModal()">新增规则</a-button>
    </div>

    <a-table :data-source="list" :columns="columns" row-key="id" :loading="loading">
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'action'">
          <a-tag :color="actionColor(record.action)">{{ record.action }}</a-tag>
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

    <a-modal v-model:open="modalVisible" :title="editId ? '编辑规则' : '新增规则'" @ok="handleSubmit" :confirm-loading="submitting" width="640px">
      <a-form :model="form" layout="vertical">
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item label="优先级" required>
              <a-input-number v-model:value="form.priority" :min="1" :max="9999" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="动作" required>
              <a-select v-model:value="form.action">
                <a-select-option value="PERMIT">允许</a-select-option>
                <a-select-option value="DENY">拒绝</a-select-option>
                <a-select-option value="PERMIT_AND_FORWARD">允许并转发</a-select-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>
        <a-form-item label="规则名称">
          <a-input v-model:value="form.name" />
        </a-form-item>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item label="源邮箱后缀">
              <a-input v-model:value="form.src_email_suffix" placeholder="@company.com" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="源分组">
              <a-select v-model:value="form.src_group" placeholder="default" :options="groupOptions" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item label="目的 IP">
              <a-input v-model:value="form.dst_ip" placeholder="192.168.1.100" />
            </a-form-item>
          </a-col>
          <a-col :span="6">
            <a-form-item label="目的端口">
              <a-input-number v-model:value="form.dst_port" :min="1" :max="65535" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="6">
            <a-form-item label="协议">
              <a-select v-model:value="form.proto">
                <a-select-option value="all">全部</a-select-option>
                <a-select-option value="tcp">TCP</a-select-option>
                <a-select-option value="udp">UDP</a-select-option>
                <a-select-option value="icmp">ICMP</a-select-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>
        <a-form-item v-if="form.action === 'PERMIT_AND_FORWARD'" label="关联转发规则">
          <a-select v-model:value="form.forward_rule_id" placeholder="选择转发规则" allow-clear>
            <a-select-option v-for="r in forwardList" :key="r.id" :value="r.id">{{ r.name }} ({{ r.ext_ip }}:{{ r.ext_port }})</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="启用">
          <a-switch v-model:checked="form.enabled" />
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
const forwardList = ref([])
const groupOptions = ref([])
const loading = ref(false)
const modalVisible = ref(false)
const submitting = ref(false)
const editId = ref(null)

const columns = [
  { title: 'ID', dataIndex: 'id', width: 60 },
  { title: '优先级', dataIndex: 'priority', width: 80 },
  { title: '名称', dataIndex: 'name' },
  { title: '源邮箱', dataIndex: 'src_email_suffix' },
  { title: '目的 IP', dataIndex: 'dst_ip' },
  { title: '目的端口', dataIndex: 'dst_port' },
  { title: '协议', dataIndex: 'proto' },
  { title: '动作', key: 'action', dataIndex: 'action' },
  { title: '操作', key: 'ops', width: 150 },
]

const defaultForm = { priority: 100, name: '', src_email_suffix: '', src_group: '', dst_ip: '', dst_port: null, proto: 'all', action: 'PERMIT', forward_rule_id: null, enabled: true }
const form = reactive({ ...defaultForm })

function actionColor(a) {
  return a === 'DENY' ? 'red' : a === 'PERMIT' ? 'green' : 'blue'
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
      await api.put(`/rules/${editId.value}`, form)
      message.success('更新成功')
    } else {
      await api.post('/rules', form)
      message.success('创建成功')
    }
    modalVisible.value = false
    await loadData()
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id) {
  await api.delete(`/rules/${id}`)
  message.success('已删除')
  await loadData()
}

async function loadData() {
  loading.value = true
  try {
    const [rulesRes, fwRes, groupRes] = await Promise.all([api.get('/rules'), api.get('/forward-rules'), api.get('/groups')])
    list.value = rulesRes.data
    forwardList.value = fwRes.data
    groupOptions.value = groupRes.data.map(g => ({ label: g.name, value: g.name }))
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

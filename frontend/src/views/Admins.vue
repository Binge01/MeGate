<template>
  <div>
    <a-card>
      <template #title>
        <span>系统用户管理</span>
      </template>
      <template #extra>
        <a-button type="primary" @click="showAddModal">新增用户</a-button>
        <a-button style="margin-left: 8px" @click="showPasswordModal">修改密码</a-button>
      </template>
      <a-table :dataSource="admins" :columns="columns" rowKey="id" :loading="loading" :pagination="{ pageSize: 20 }">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'action'">
            <a-button type="link" @click="showEditModal(record)">编辑</a-button>
            <a-popconfirm title="确定删除该用户？" @confirm="handleDelete(record.id)">
              <a-button type="link" danger :disabled="admins.length <= 1">删除</a-button>
            </a-popconfirm>
          </template>
        </template>
      </a-table>
    </a-card>

    <a-modal v-model:open="modalOpen" :title="editing ? '编辑用户' : '新增用户'" @ok="handleSave" :confirmLoading="saving">
      <a-form :model="form" layout="vertical">
        <a-form-item label="用户名" required>
          <a-input v-model:value="form.username" :disabled="!!editing" />
        </a-form-item>
        <a-form-item :label="editing ? '新密码（留空不修改）' : '密码'" required>
          <a-input-password v-model:value="form.password" />
        </a-form-item>
        <a-form-item label="邮箱">
          <a-input v-model:value="form.email" />
        </a-form-item>
        <a-form-item label="角色">
          <a-select v-model:value="form.role">
            <a-select-option value="admin">管理员</a-select-option>
            <a-select-option value="viewer">只读用户</a-select-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:open="pwdModalOpen" title="修改密码" @ok="handleChangePassword" :confirmLoading="savingPwd">
      <a-form :model="pwdForm" layout="vertical">
        <a-form-item label="原密码" required>
          <a-input-password v-model:value="pwdForm.old_password" />
        </a-form-item>
        <a-form-item label="新密码" required>
          <a-input-password v-model:value="pwdForm.new_password" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../api'

const columns = [
  { title: 'ID', dataIndex: 'id', width: 60 },
  { title: '用户名', dataIndex: 'username' },
  { title: '邮箱', dataIndex: 'email' },
  { title: '角色', dataIndex: 'role' },
  { title: '最后登录', dataIndex: 'last_login', customRender: ({ text }) => text || '-' },
  { title: '创建时间', dataIndex: 'created_at' },
  { title: '操作', key: 'action', width: 150 },
]

const admins = ref([])
const loading = ref(false)
const modalOpen = ref(false)
const editing = ref(null)
const saving = ref(false)
const form = ref({ username: '', password: '', email: '', role: 'admin' })

const pwdModalOpen = ref(false)
const savingPwd = ref(false)
const pwdForm = ref({ old_password: '', new_password: '' })

async function fetchList() {
  loading.value = true
  try {
    const res = await api.get('/admins')
    admins.value = res.data
  } finally {
    loading.value = false
  }
}

function showAddModal() {
  editing.value = null
  form.value = { username: '', password: '', email: '', role: 'admin' }
  modalOpen.value = true
}

function showEditModal(record) {
  editing.value = record
  form.value = { username: record.username, password: '', email: record.email, role: record.role }
  modalOpen.value = true
}

async function handleSave() {
  saving.value = true
  try {
    if (editing.value) {
      await api.put(`/admins/${editing.value.id}`, form.value)
    } else {
      await api.post('/admins', form.value)
    }
    modalOpen.value = false
    await fetchList()
  } finally {
    saving.value = false
  }
}

async function handleDelete(id) {
  await api.delete(`/admins/${id}`)
  await fetchList()
}

function showPasswordModal() {
  pwdForm.value = { old_password: '', new_password: '' }
  pwdModalOpen.value = true
}

async function handleChangePassword() {
  savingPwd.value = true
  try {
    await api.put('/admins/password', pwdForm.value)
    pwdModalOpen.value = false
  } finally {
    savingPwd.value = false
  }
}

onMounted(fetchList)
</script>

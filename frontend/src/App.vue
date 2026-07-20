<template>
  <a-config-provider :locale="zhCN">
    <div v-if="isLogin" style="min-height: 100vh">
      <router-view />
    </div>
    <a-layout v-else style="min-height: 100vh">
      <a-layout-sider v-model:collapsed="collapsed" :trigger="null" collapsible>
        <div class="logo">MeGate</div>
        <a-menu theme="dark" v-model:selectedKeys="selectedKeys" mode="inline" @click="handleMenuClick">
          <a-menu-item key="/dashboard">
            <DashboardOutlined />
            <span>仪表盘</span>
          </a-menu-item>
          <a-menu-item key="/groups">
            <TeamOutlined />
            <span>分组管理</span>
          </a-menu-item>
          <a-menu-item key="/admins">
            <UserOutlined />
            <span>系统用户</span>
          </a-menu-item>
          <a-menu-item key="/bindings">
            <SafetyOutlined />
            <span>设备绑定</span>
          </a-menu-item>
          <a-menu-item key="/rules">
            <LockOutlined />
            <span>ACL 规则</span>
          </a-menu-item>
          <a-menu-item key="/forward-rules">
            <SwapOutlined />
            <span>转发规则</span>
          </a-menu-item>
          <a-menu-item key="/logs">
            <FileTextOutlined />
            <span>审计日志</span>
          </a-menu-item>
        </a-menu>
      </a-layout-sider>
      <a-layout>
        <a-layout-header style="background: #fff; padding: 0 24px; display: flex; justify-content: space-between; align-items: center">
          <a-button type="text" @click="collapsed = !collapsed">
            <MenuUnfoldOutlined v-if="collapsed" />
            <MenuFoldOutlined v-else />
          </a-button>
          <a-dropdown>
            <a-button type="text">{{ username }} <DownOutlined /></a-button>
            <template #overlay>
              <a-menu>
                <a-menu-item @click="logout">退出登录</a-menu-item>
              </a-menu>
            </template>
          </a-dropdown>
        </a-layout-header>
        <a-layout-content style="margin: 24px; padding: 24px; background: #fff; min-height: 280px">
          <router-view />
        </a-layout-content>
      </a-layout>
    </a-layout>
  </a-config-provider>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import zhCN from 'ant-design-vue/es/locale/zh_CN'
import {
  DashboardOutlined,
  SafetyOutlined,
  LockOutlined,
  SwapOutlined,
  FileTextOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  DownOutlined,
  TeamOutlined,
  UserOutlined,
} from '@ant-design/icons-vue'

const route = useRoute()
const router = useRouter()
const collapsed = ref(false)
const username = ref(localStorage.getItem('username') || 'admin')

const isLogin = computed(() => route.path === '/login')
const selectedKeys = ref([route.path])

watch(() => route.path, (p) => { selectedKeys.value = [p] })

function handleMenuClick({ key }) {
  router.push(key)
}

function logout() {
  localStorage.removeItem('token')
  localStorage.removeItem('username')
  router.push('/login')
}
</script>

<style>
.logo {
  height: 32px;
  margin: 16px;
  color: #fff;
  font-size: 20px;
  font-weight: bold;
  text-align: center;
  line-height: 32px;
}
</style>

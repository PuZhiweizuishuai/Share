<template>
  <div class="page-shell">
    <PageHeader
      title="系统管理"
      subtitle="账号安全、站点参数、数据迁移与 AI 配置"
      icon="mdi-shield-account-outline"
      color="deep-purple"
      :chips="statusChips"
    ></PageHeader>

    <!-- 未登录：登录表单 -->
    <v-card v-if="!logged" class="mt-4 login-card">
      <v-card-item>
        <template #prepend>
          <v-avatar color="primary" variant="tonal" rounded="lg" size="44">
            <v-icon icon="mdi-login-variant"></v-icon>
          </v-avatar>
        </template>
        <v-card-title class="text-subtitle-1 font-weight-bold">管理员登录</v-card-title>
        <v-card-subtitle class="text-body-2">登录后可以管理站点数据与配置</v-card-subtitle>
      </v-card-item>

      <v-card-text>
        <v-text-field
          v-model="user.username"
          label="账号"
          prepend-inner-icon="mdi-account-outline"
          autocomplete="username"
          clearable
        ></v-text-field>

        <v-text-field
          v-model="user.password"
          class="mt-3"
          label="密码"
          prepend-inner-icon="mdi-lock-outline"
          :type="showPassword ? 'text' : 'password'"
          :append-inner-icon="showPassword ? 'mdi-eye-off-outline' : 'mdi-eye-outline'"
          autocomplete="current-password"
          clearable
          @click:append-inner="showPassword = !showPassword"
          @keyup.enter="userLogin"
        ></v-text-field>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="pa-4">
        <v-spacer></v-spacer>
        <v-btn color="primary" variant="flat" prepend-icon="mdi-login" :loading="logging" @click="userLogin">
          登录
        </v-btn>
      </v-card-actions>
    </v-card>

    <!-- 已登录 -->
    <template v-else>
      <v-tabs v-model="tab" class="mt-4" color="primary" density="comfortable" align-tabs="start">
        <v-tab value="account">
          <v-icon icon="mdi-account-key-outline" start></v-icon>
          账号与安全
        </v-tab>
        <v-tab value="site">
          <v-icon icon="mdi-tune-variant" start></v-icon>
          站点设置
        </v-tab>
        <v-tab value="data">
          <v-icon icon="mdi-database-arrow-up-outline" start></v-icon>
          数据迁移
        </v-tab>
        <v-tab value="ai">
          <v-icon icon="mdi-robot-outline" start></v-icon>
          AI 配置
        </v-tab>
      </v-tabs>

      <v-divider></v-divider>

      <v-window v-model="tab" class="mt-4">
        <!-- 账号与安全 -->
        <v-window-item value="account">
          <v-card>
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">修改密码 / 用户名</v-card-title>
              <v-card-subtitle class="text-body-2">新用户名留空则只修改密码，修改成功后需要重新登录</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <v-row>
                <v-col cols="12" sm="6">
                  <v-text-field
                    v-model="user.username"
                    label="当前账号"
                    prepend-inner-icon="mdi-account-outline"
                    clearable
                  ></v-text-field>
                </v-col>
                <v-col cols="12" sm="6">
                  <v-text-field
                    v-model="user.newUsername"
                    label="新用户名（可选）"
                    prepend-inner-icon="mdi-account-plus-outline"
                    clearable
                  ></v-text-field>
                </v-col>
                <v-col cols="12" sm="6">
                  <v-text-field
                    v-model="user.oldPassword"
                    label="旧密码"
                    prepend-inner-icon="mdi-lock-outline"
                    type="password"
                    clearable
                  ></v-text-field>
                </v-col>
                <v-col cols="12" sm="6">
                  <v-text-field
                    v-model="user.password"
                    label="新密码"
                    prepend-inner-icon="mdi-lock-reset"
                    type="password"
                    clearable
                  ></v-text-field>
                </v-col>
              </v-row>
            </v-card-text>

            <v-divider></v-divider>

            <v-card-actions class="pa-4">
              <v-spacer></v-spacer>
              <v-btn color="primary" variant="flat" prepend-icon="mdi-content-save-outline" @click="updatePassword">
                保存修改
              </v-btn>
            </v-card-actions>
          </v-card>

          <!-- IP 白名单 -->
          <v-card class="mt-4">
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">IP 白名单</v-card-title>
              <v-card-subtitle class="text-body-2">白名单中的 IP 可以免登录访问管理接口</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <v-list v-if="items.length" class="whitelist" lines="one">
                <v-list-item v-for="(item, i) in items" :key="i">
                  <template #prepend>
                    <v-avatar color="primary" variant="tonal" size="34">
                      <v-icon size="18" icon="mdi-ip-network-outline"></v-icon>
                    </v-avatar>
                  </template>
                  <v-list-item-title>{{ item.ip }}</v-list-item-title>
                  <v-list-item-subtitle>创建人：{{ item.createUser }}</v-list-item-subtitle>
                  <template #append>
                    <v-btn
                      icon="mdi-delete-outline"
                      variant="text"
                      size="small"
                      color="error"
                      aria-label="删除"
                      @click="deleteIP(item)"
                    ></v-btn>
                  </template>
                </v-list-item>
              </v-list>

              <v-alert v-else type="info" variant="tonal" density="compact">暂无白名单</v-alert>

              <v-text-field
                v-model="ipdata"
                class="mt-4"
                label="新增 IP"
                prepend-inner-icon="mdi-ip"
                placeholder="例如 192.168.0.100"
                clearable
                @keyup.enter="addWhitelIP"
              ></v-text-field>
            </v-card-text>

            <v-divider></v-divider>

            <v-card-actions class="pa-4">
              <v-btn variant="text" prepend-icon="mdi-refresh" @click="getWhitelist">刷新</v-btn>
              <v-spacer></v-spacer>
              <v-btn color="primary" variant="flat" prepend-icon="mdi-plus" @click="addWhitelIP">增加</v-btn>
            </v-card-actions>
          </v-card>
        </v-window-item>

        <!-- 站点设置 -->
        <v-window-item value="site">
          <v-card>
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">上传文件大小限制</v-card-title>
              <v-card-subtitle class="text-body-2">单位 MB，对所有用户的单文件上传生效</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <v-row>
                <v-col cols="12" md="6">
                  <v-text-field
                    v-model="fileMax"
                    type="number"
                    label="最大上传大小（MB）"
                    prepend-inner-icon="mdi-file-upload-outline"
                    :rules="[() => checkNumber() || '必须是数字且不为空']"
                  ></v-text-field>
                </v-col>
              </v-row>
            </v-card-text>

            <v-divider></v-divider>

            <v-card-actions class="pa-4">
              <v-spacer></v-spacer>
              <v-btn color="primary" variant="flat" prepend-icon="mdi-content-save-outline" @click="settingFileMax">
                保存
              </v-btn>
            </v-card-actions>
          </v-card>

          <v-card class="mt-4">
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">快捷入口</v-card-title>
              <v-card-subtitle class="text-body-2">常用管理功能</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <div class="d-flex flex-wrap ga-2">
                <v-btn variant="tonal" color="primary" prepend-icon="mdi-cog-outline" to="/setting">
                  偏好设置
                </v-btn>
                <v-btn variant="tonal" color="purple" prepend-icon="mdi-share-all-outline" to="/shared">
                  已共享管理
                </v-btn>
                <v-btn variant="tonal" color="secondary" prepend-icon="mdi-folder-outline" to="/file">
                  文件列表
                </v-btn>
              </div>
            </v-card-text>
          </v-card>
        </v-window-item>

        <!-- 数据迁移 -->
        <v-window-item value="data">
          <v-card>
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">全表迁移（推荐）</v-card-title>
              <v-card-subtitle class="text-body-2">导出全部数据为 JSON，可在另一个后端导入</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <v-alert type="info" variant="tonal" density="compact" class="mb-4">
                磁盘中的文件需要手动拷贝 <code>file/</code> 目录。
              </v-alert>

              <div class="d-flex flex-wrap ga-3 align-center">
                <v-btn
                  color="success"
                  variant="flat"
                  prepend-icon="mdi-download"
                  :loading="exporting"
                  @click="exportAll"
                >
                  导出全部数据
                </v-btn>

                <v-file-input
                  label="选择导出的 JSON 文件"
                  accept=".json,application/json"
                  prepend-icon="mdi-upload"
                  density="compact"
                  hide-details
                  class="migrate-input"
                  @change="onImportFile"
                ></v-file-input>

                <v-btn
                  color="primary"
                  variant="flat"
                  prepend-icon="mdi-database-import"
                  :loading="importing"
                  @click="importAll"
                >
                  导入全部
                </v-btn>
              </div>
            </v-card-text>
          </v-card>

          <v-card class="mt-4">
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">单表迁移</v-card-title>
              <v-card-subtitle class="text-body-2">分别导出或导入 Share / File 表</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <div class="migrate-row">
                <v-btn
                  variant="tonal"
                  color="primary"
                  prepend-icon="mdi-download"
                  :loading="exportingShare"
                  @click="exportShare"
                >
                  导出 Share
                </v-btn>
                <v-file-input
                  label="选择 Share JSON 文件"
                  accept=".json,application/json"
                  prepend-icon="mdi-upload"
                  density="compact"
                  hide-details
                  class="migrate-input"
                  @change="(f) => onImportSingleFile(f, 'share')"
                ></v-file-input>
              </div>

              <div class="migrate-row mt-3">
                <v-btn
                  variant="tonal"
                  color="primary"
                  prepend-icon="mdi-download"
                  :loading="exportingFile"
                  @click="exportFile"
                >
                  导出 File
                </v-btn>
                <v-file-input
                  label="选择 File JSON 文件"
                  accept=".json,application/json"
                  prepend-icon="mdi-upload"
                  density="compact"
                  hide-details
                  class="migrate-input"
                  @change="(f) => onImportSingleFile(f, 'file')"
                ></v-file-input>
              </div>
            </v-card-text>
          </v-card>
        </v-window-item>

        <!-- AI 配置 -->
        <v-window-item value="ai">
          <v-card>
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">AI 服务配置</v-card-title>
              <v-card-subtitle class="text-body-2">JSON 格式，包含各服务地址与密钥</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <v-textarea
                v-model="aiConfig"
                label="配置内容"
                rows="6"
                auto-grow
                class="config-textarea"
              ></v-textarea>
            </v-card-text>

            <v-divider></v-divider>

            <v-card-actions class="pa-4">
              <v-spacer></v-spacer>
              <v-btn color="primary" variant="flat" prepend-icon="mdi-content-save-outline" @click="submitAiConfig">
                保存配置
              </v-btn>
            </v-card-actions>
          </v-card>

          <v-card class="mt-4">
            <v-card-item>
              <template #prepend>
                <v-avatar color="secondary" variant="tonal" rounded="lg" size="40">
                  <v-icon icon="mdi-ticket-confirmation-outline"></v-icon>
                </v-avatar>
              </template>
              <v-card-title class="text-subtitle-1 font-weight-bold">邀请码</v-card-title>
              <v-card-subtitle class="text-body-2">用于开通 AI 功能的访问凭证</v-card-subtitle>
              <template #append>
                <v-btn
                  color="secondary"
                  variant="tonal"
                  size="small"
                  prepend-icon="mdi-plus"
                  @click="createCode"
                >
                  生成
                </v-btn>
              </template>
            </v-card-item>

            <v-card-text>
              <v-list v-if="invitationCodeList.length" class="whitelist">
                <v-list-item v-for="(item, i) in invitationCodeList" :key="i">
                  <v-list-item-title class="text-body-2">{{ item.name }}</v-list-item-title>
                  <template #append>
                    <v-btn
                      size="small"
                      variant="text"
                      color="primary"
                      prepend-icon="mdi-history"
                      @click="seeAiUserlog(item)"
                    >
                      使用日志
                    </v-btn>
                    <v-btn
                      icon="mdi-delete-outline"
                      variant="text"
                      size="small"
                      color="error"
                      aria-label="删除邀请码"
                      @click="deleteAICode(item)"
                    ></v-btn>
                  </template>
                </v-list-item>
              </v-list>

              <v-alert v-else type="info" variant="tonal" density="compact">暂无邀请码</v-alert>
            </v-card-text>
          </v-card>
        </v-window-item>
      </v-window>
    </template>

    <!-- 邀请码使用记录 -->
    <AppDialog
      v-model="showAiUserDialog"
      title="邀请码使用记录"
      :subtitle="nowInvitationCode.name || ''"
      icon="mdi-history"
      max-width="900"
    >
      <ViewLogTable v-if="showAiUserDialog" :target="nowInvitationCode.id" :types="2"></ViewLogTable>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showAiUserDialog = false">关闭</v-btn>
      </template>
    </AppDialog>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import ViewLogTable from '@/components/view-log-list.vue'
import PageHeader from '@/components/ui/page-header.vue'
import AppDialog from '@/components/ui/app-dialog.vue'

export default {
  name: 'SysInfoPage',
  components: { ViewLogTable, PageHeader, AppDialog },
  data () {
    return {
      logged: false,
      tab: 'account',
      showPassword: false,
      logging: false,
      user: {
        username: '',
        password: '',
        oldPassword: '',
        newUsername: ''
      },
      ipdata: '',
      items: [],
      fileMax: 0,
      aiConfig: '',
      invitationCodeList: [],
      showAiUserDialog: false,
      nowInvitationCode: { id: 0 },
      exporting: false,
      importing: false,
      exportingShare: false,
      exportingFile: false,
      pendingImportData: null,
      snackbar: false,
      snackbarColor: 'success',
      message: ''
    }
  },
  computed: {
    statusChips () {
      return this.logged
        ? [
            { icon: 'mdi-shield-check-outline', text: '已登录', color: 'success' },
            { icon: 'mdi-account-outline', text: this.user.username || '管理员' }
          ]
        : [{ icon: 'mdi-shield-off-outline', text: '未登录', color: 'warning' }]
    }
  },
  created () {
    this.checkLogin()
  },
  methods: {
    toast (message, color = 'success') {
      this.message = message
      this.snackbarColor = color
      this.snackbar = true
    },

    checkLogin () {
      this.httpGet('/login/check', (json) => {
        this.logged = json.status === 200
        if (this.logged) {
          this.loadAll()
        }
      })
    },

    loadAll () {
      this.getWhitelist()
      this.getFileMax()
      this.getInvitationCode()
      this.getAiConfig()
    },

    userLogin () {
      if (!this.user.username || !this.user.password) {
        this.toast('请输入账号与密码', 'warning')
        return
      }

      this.logging = true
      this.httpPost('/login', this.user, (json) => {
        this.logging = false

        if (json.data) {
          this.logged = true
          this.user.password = ''
          this.toast('登录成功')
          this.loadAll()
        } else {
          this.toast(json.message || '登录失败，请检查账号与密码', 'error')
        }
      })
    },

    updatePassword () {
      if (!this.user.username || !this.user.password || !this.user.oldPassword) {
        this.toast('请填写当前账号、旧密码与新密码', 'warning')
        return
      }

      this.httpPost('/admin/change/password', this.user, (json) => {
        if (json.data) {
          this.toast('修改成功，请重新登录')
          this.logged = false
          this.user.newUsername = ''
          this.user.oldPassword = ''
          this.user.password = ''
        } else {
          this.toast(json.message || '修改失败，请检查账号与旧密码', 'error')
        }
      })
    },

    // ===== 白名单 =====
    getWhitelist () {
      this.httpGet('/admin/whitelist', (json) => {
        this.items = json.status === 200 ? (json.data || []) : []
      })
    },

    addWhitelIP () {
      const ip = (this.ipdata || '').trim()
      if (!ip) {
        this.toast('请输入 IP 地址', 'warning')
        return
      }
      this.httpPost('/admin/whitelist/add', ip, (json) => {
        if (json.status === 200) {
          this.toast('已添加')
          this.ipdata = ''
          this.getWhitelist()
        } else {
          this.toast(json.message || '添加失败', 'error')
        }
      })
    },

    deleteIP (item) {
      this.httpPost('/admin/whitelist/delete', item, (json) => {
        if (json.status === 200) {
          this.toast('已删除')
        } else {
          this.toast(json.message || '删除失败', 'error')
        }
        this.getWhitelist()
      })
    },

    // ===== 上传限制 =====
    checkNumber () {
      if (this.fileMax === null || this.fileMax === '') {
        return false
      }
      return !Number.isNaN(parseInt(this.fileMax, 10))
    },

    settingFileMax () {
      if (!this.checkNumber()) {
        this.toast('请输入有效的数字', 'warning')
        return
      }
      this.httpPost('/upload/setting/filemax?type=sysinfo', { uploadFileMax: this.fileMax }, (json) => {
        this.toast(json.message || (json.status === 200 ? '保存成功' : '保存失败'), json.status === 200 ? 'success' : 'error')
      })
    },

    getFileMax () {
      this.httpGet('/upload/disk', (json) => {
        if (json.status === 200 && json.data) {
          this.fileMax = json.data.uploadFileMax
        }
      })
    },

    // ===== AI 配置 =====
    submitAiConfig () {
      try {
        JSON.parse(this.aiConfig)
      } catch (e) {
        this.toast('配置不是合法的 JSON，请检查后保存', 'error')
        return
      }

      this.httpPost('/ai/save', { configMessage: this.aiConfig }, (json) => {
        this.toast(json.message || (json.status === 200 ? '配置已保存' : '保存失败'), json.status === 200 ? 'success' : 'error')
      })
    },

    getAiConfig () {
      this.httpPost('/ai/config', { invitationCode: '' }, (json) => {
        if (json.status === 200 && json.data) {
          this.aiConfig = json.data.configMessage || ''
        }
      })
    },

    createCode () {
      this.httpPost('/ai/invitation', null, (json) => {
        if (json.status === 200) {
          this.toast('邀请码已生成')
          this.getInvitationCode()
        } else {
          this.toast(json.message || '生成失败', 'error')
        }
      })
    },

    getInvitationCode () {
      this.httpGet('/ai/invitation/list', (json) => {
        this.invitationCodeList = json.status === 200 ? (json.data || []) : []
      })
    },

    deleteAICode (item) {
      this.httpPost('/ai/invitation/delete', item, (json) => {
        if (json.status === 200) {
          this.toast('已删除')
        } else {
          this.toast(json.message || '删除失败', 'error')
        }
        this.getInvitationCode()
      })
    },

    seeAiUserlog (item) {
      this.nowInvitationCode = item
      this.showAiUserDialog = true
    },

    // ===== 数据迁移 =====
    pickFile (file) {
      return Array.isArray(file) ? file[0] : file
    },

    downloadJson (data, filename) {
      const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = filename
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    },

    parseJsonFile (file) {
      return new Promise((resolve, reject) => {
        const target = this.pickFile(file)
        if (!target) {
          reject(new Error('未选择文件'))
          return
        }
        const reader = new FileReader()
        reader.onload = (event) => {
          try {
            resolve(JSON.parse(event.target.result))
          } catch (err) {
            reject(new Error(`JSON 解析失败：${err.message}`))
          }
        }
        reader.onerror = () => reject(new Error('文件读取失败'))
        reader.readAsText(target)
      })
    },

    timestamp () {
      const d = new Date()
      const p = (n) => String(n).padStart(2, '0')
      return `${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}${p(d.getHours())}${p(d.getMinutes())}`
    },

    exportAll () {
      this.exporting = true
      this.httpGet('/admin/move/all', (json) => {
        this.exporting = false

        if (json.status === 200 && json.data) {
          this.downloadJson(json.data, `share-data-all-${this.timestamp()}.json`)
          this.toast('导出成功')
        } else {
          this.toast(`导出失败：${json.message || ''}`, 'error')
        }
      })
    },

    onImportFile (file) {
      this.parseJsonFile(file).then((data) => {
        this.pendingImportData = data
        this.toast('文件已加载，点击「导入全部」开始导入', 'info')
      }).catch((err) => {
        this.toast(err.message, 'error')
      })
    },

    importAll () {
      if (!this.pendingImportData) {
        this.toast('请先选择 JSON 文件', 'warning')
        return
      }

      this.importing = true
      this.httpPost('/admin/move/all/save', this.pendingImportData, (json) => {
        this.importing = false

        if (json.status === 200) {
          this.toast('导入成功')
          this.pendingImportData = null
        } else {
          this.toast(`导入失败：${json.message || ''}`, 'error')
        }
      })
    },

    exportShare () {
      this.exportingShare = true
      this.httpGet('/admin/move/share', (json) => {
        this.exportingShare = false

        if (json.status === 200 && json.data) {
          this.downloadJson(json.data.share || [], `share-table-${this.timestamp()}.json`)
          this.toast('Share 导出成功')
        } else {
          this.toast(`导出失败：${json.message || ''}`, 'error')
        }
      })
    },

    exportFile () {
      this.exportingFile = true
      this.httpGet('/admin/move/file', (json) => {
        this.exportingFile = false

        if (json.status === 200 && json.data) {
          this.downloadJson(json.data.file || [], `file-table-${this.timestamp()}.json`)
          this.toast('File 导出成功')
        } else {
          this.toast(`导出失败：${json.message || ''}`, 'error')
        }
      })
    },

    onImportSingleFile (file, type) {
      this.parseJsonFile(file).then((data) => {
        // 兼容数组与 { share: [...] } / { file: [...] } 两种格式
        const payload = !Array.isArray(data) && data[type] ? data[type] : data
        const url = type === 'share' ? '/admin/move/share/save' : '/admin/move/file/save'

        this.httpPost(url, payload, (json) => {
          if (json.status === 200) {
            this.toast(`${type} 导入成功`)
          } else {
            this.toast(`导入失败：${json.message || ''}`, 'error')
          }
        })
      }).catch((err) => {
        this.toast(err.message, 'error')
      })
    }
  }
}
</script>

<style scoped>
.login-card {
  max-width: 480px;
  margin: 0 auto;
}

.whitelist {
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 12px;
  overflow: hidden;
}

.whitelist :deep(.v-list-item) {
  border-bottom: 1px solid rgba(var(--v-border-color), 0.6);
}

.whitelist :deep(.v-list-item:last-child) {
  border-bottom: none;
}

.migrate-input {
  max-width: 360px;
  min-width: 220px;
}

.migrate-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}

.config-textarea :deep(textarea) {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12.5px;
}
</style>

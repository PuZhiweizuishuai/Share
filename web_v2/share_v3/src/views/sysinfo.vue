<template>
  <div class="page-shell">
    <PageHeader
      :title="headerTitle"
      :subtitle="headerSubtitle"
      icon="mdi-shield-account-outline"
      color="deep-purple"
      :chips="statusChips"
    >
      <template v-if="logged" #actions>
        <v-btn variant="tonal" color="error" prepend-icon="mdi-logout" @click="logout">
          退出登录
        </v-btn>
      </template>
    </PageHeader>

    <!-- 未登录：登录 / 注册 -->
    <v-card v-if="!logged" class="mt-4 login-card">
      <v-tabs v-model="authTab" color="primary" density="comfortable" grow>
        <v-tab value="login">
          <v-icon icon="mdi-login-variant" start></v-icon>
          登录
        </v-tab>
        <v-tab v-if="registerEnabled" value="register">
          <v-icon icon="mdi-account-plus-outline" start></v-icon>
          注册
        </v-tab>
      </v-tabs>
      <v-divider></v-divider>

      <v-window v-model="authTab">
        <!-- 登录 -->
        <v-window-item value="login">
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
            <span class="text-caption text-medium-emphasis">
              {{ registerEnabled ? '没有账号？可切换到「注册」创建账号' : '当前未开放注册，请联系管理员' }}
            </span>
            <v-spacer></v-spacer>
            <v-btn color="primary" variant="flat" prepend-icon="mdi-login" :loading="logging" @click="userLogin">
              登录
            </v-btn>
          </v-card-actions>
        </v-window-item>

        <!-- 注册 -->
        <v-window-item value="register">
          <v-card-text>
            <v-text-field
              v-model="registerForm.email"
              label="邮箱"
              prepend-inner-icon="mdi-email-outline"
              autocomplete="email"
              maxlength="128"
            ></v-text-field>
            <v-text-field
              v-model="registerForm.username"
              class="mt-3"
              label="账号"
              prepend-inner-icon="mdi-account-outline"
              autocomplete="username"
              maxlength="32"
            ></v-text-field>
            <v-text-field
              v-model="registerForm.password"
              class="mt-3"
              label="密码（至少 6 位）"
              prepend-inner-icon="mdi-lock-outline"
              :type="showRegisterPassword ? 'text' : 'password'"
              :append-inner-icon="showRegisterPassword ? 'mdi-eye-off-outline' : 'mdi-eye-outline'"
              autocomplete="new-password"
              @click:append-inner="showRegisterPassword = !showRegisterPassword"
            ></v-text-field>
            <v-text-field
              v-model="registerForm.confirmPassword"
              class="mt-3"
              label="确认密码"
              prepend-inner-icon="mdi-lock-check-outline"
              :type="showRegisterPassword ? 'text' : 'password'"
              autocomplete="new-password"
              @keyup.enter="submitRegister"
            ></v-text-field>
            <v-alert v-if="registerError" type="error" variant="tonal" density="compact" class="mt-3">
              {{ registerError }}
            </v-alert>
          </v-card-text>

          <v-divider></v-divider>

          <v-card-actions class="pa-4">
            <span class="text-caption text-medium-emphasis">注册后可使用文件上传、文本分享与私有标签</span>
            <v-spacer></v-spacer>
            <v-btn
              color="primary"
              variant="flat"
              prepend-icon="mdi-account-plus-outline"
              :loading="registering"
              @click="submitRegister"
            >
              注册并登录
            </v-btn>
          </v-card-actions>
        </v-window-item>
      </v-window>
    </v-card>

    <!-- 已登录 -->
    <template v-else>
      <v-tabs v-model="tab" class="mt-4" color="primary" density="comfortable" align-tabs="start">
        <v-tab value="account">
          <v-icon icon="mdi-account-key-outline" start></v-icon>
          账号与安全
        </v-tab>
        <v-tab v-if="isAdmin" value="users">
          <v-icon icon="mdi-account-group-outline" start></v-icon>
          用户管理
        </v-tab>
        <v-tab v-if="isAdmin" value="site">
          <v-icon icon="mdi-tune-variant" start></v-icon>
          站点设置
        </v-tab>
        <v-tab v-if="isAdmin" value="data">
          <v-icon icon="mdi-database-arrow-up-outline" start></v-icon>
          数据迁移
        </v-tab>
        <v-tab v-if="isAdmin" value="ai">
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
              <v-card-subtitle class="text-body-2">
                当前账号：{{ currentUser.username }}。新用户名留空则只修改密码，修改成功后需要重新登录
              </v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <v-row>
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
                    label="新密码（至少 6 位）"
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

          <!-- IP 白名单（仅管理员） -->
          <v-card v-if="isAdmin" class="mt-4">
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">IP 白名单</v-card-title>
              <v-card-subtitle class="text-body-2">
                白名单中的 IP 可以免登录进行文件管理与阅读公开文本，但无法访问用户私有标签内容
              </v-card-subtitle>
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

        <!-- 用户管理（仅管理员） -->
        <v-window-item v-if="isAdmin" value="users">
          <!-- 注册开关 -->
          <v-card>
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">注册设置</v-card-title>
              <v-card-subtitle class="text-body-2">开启后，访客可在登录页自行注册普通账号</v-card-subtitle>
            </v-card-item>

            <v-card-text>
              <v-switch
                v-model="registerEnabled"
                color="primary"
                inset
                hide-details
                label="开放用户注册"
              ></v-switch>
            </v-card-text>

            <v-divider></v-divider>

            <v-card-actions class="pa-4">
              <v-spacer></v-spacer>
              <v-btn
                color="primary"
                variant="flat"
                prepend-icon="mdi-content-save-outline"
                :loading="savingRegistration"
                @click="saveRegistration"
              >
                保存设置
              </v-btn>
            </v-card-actions>
          </v-card>

          <!-- 用户管理 -->
          <v-card class="mt-4">
            <v-card-item>
              <v-card-title class="text-subtitle-1 font-weight-bold">用户管理</v-card-title>
              <v-card-subtitle class="text-body-2">添加、编辑或移除站点账号；管理员可查看全部内容</v-card-subtitle>
              <template #append>
                <v-btn color="primary" variant="tonal" size="small" prepend-icon="mdi-account-plus-outline" @click="openUserCreate">
                  添加账号
                </v-btn>
              </template>
            </v-card-item>

            <v-card-text>
              <v-list v-if="users.length" class="user-list" lines="two">
                <v-list-item v-for="u in users" :key="u.id">
                  <template #prepend>
                    <v-avatar :color="u.role === 'admin' ? 'deep-purple' : 'primary'" variant="tonal" size="38">
                      <v-icon size="20" :icon="u.role === 'admin' ? 'mdi-shield-account-outline' : 'mdi-account-outline'"></v-icon>
                    </v-avatar>
                  </template>
                  <v-list-item-title class="d-flex align-center flex-wrap ga-2">
                    <span>{{ u.username }}</span>
                    <v-chip size="x-small" variant="tonal" :color="u.role === 'admin' ? 'deep-purple' : 'primary'">
                      {{ u.role === 'admin' ? '管理员' : '普通用户' }}
                    </v-chip>
                    <v-chip v-if="u.id === currentUser.id" size="x-small" variant="tonal" color="success">
                      当前账号
                    </v-chip>
                  </v-list-item-title>
                  <v-list-item-subtitle>
                    {{ u.email || '未设置邮箱' }}<template v-if="u.createTime"> · {{ formatDateTime(u.createTime) }}</template>
                  </v-list-item-subtitle>
                  <template #append>
                    <v-btn
                      icon="mdi-pencil-outline"
                      variant="text"
                      size="small"
                      color="primary"
                      :aria-label="`编辑账号 ${u.username}`"
                      @click="openUserEdit(u)"
                    ></v-btn>
                    <v-btn
                      icon="mdi-delete-outline"
                      variant="text"
                      size="small"
                      color="error"
                      :disabled="u.id === currentUser.id"
                      :aria-label="`移除账号 ${u.username}`"
                      @click="askDeleteUser(u)"
                    ></v-btn>
                  </template>
                </v-list-item>
              </v-list>
              <v-alert v-else type="info" variant="tonal" density="compact">暂无用户</v-alert>
            </v-card-text>

            <v-divider></v-divider>

            <v-card-actions class="pa-4">
              <v-btn variant="text" prepend-icon="mdi-refresh" @click="getUsers">刷新</v-btn>
              <v-spacer></v-spacer>
              <v-btn color="primary" variant="flat" prepend-icon="mdi-account-plus-outline" @click="openUserCreate">添加账号</v-btn>
            </v-card-actions>
          </v-card>
        </v-window-item>

        <!-- 站点设置（仅管理员） -->
        <v-window-item v-if="isAdmin" value="site">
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

        <!-- 数据迁移（仅管理员） -->
        <v-window-item v-if="isAdmin" value="data">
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

        <!-- AI 配置（仅管理员） -->
        <v-window-item v-if="isAdmin" value="ai">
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

    <!-- 添加 / 编辑用户 -->
    <AppDialog
      v-model="showUserDialog"
      :title="userForm.id ? '编辑用户' : '添加账号'"
      :subtitle="userForm.id ? '可修改邮箱、角色或重置密码' : '创建一个新的站点账号'"
      :icon="userForm.id ? 'mdi-account-edit-outline' : 'mdi-account-plus-outline'"
      max-width="480"
    >
      <v-alert v-if="userFormError" type="error" variant="tonal" density="compact" class="mb-3">
        {{ userFormError }}
      </v-alert>
      <v-text-field
        v-model="userForm.username"
        label="账号"
        prepend-inner-icon="mdi-account-outline"
        :disabled="!!userForm.id"
        maxlength="32"
      ></v-text-field>
      <v-text-field
        v-model="userForm.email"
        class="mt-1"
        label="邮箱"
        prepend-inner-icon="mdi-email-outline"
        maxlength="128"
      ></v-text-field>
      <v-select
        v-model="userForm.role"
        class="mt-1"
        :items="roleOptions"
        item-title="title"
        item-value="value"
        label="角色"
        prepend-inner-icon="mdi-shield-account-outline"
      ></v-select>
      <v-text-field
        v-model="userForm.password"
        class="mt-1"
        :label="userForm.id ? '新密码（留空不修改）' : '初始密码（至少 6 位）'"
        prepend-inner-icon="mdi-lock-outline"
        :type="showUserPassword ? 'text' : 'password'"
        :append-inner-icon="showUserPassword ? 'mdi-eye-off-outline' : 'mdi-eye-outline'"
        autocomplete="new-password"
        @click:append-inner="showUserPassword = !showUserPassword"
        @keyup.enter="submitUser"
      ></v-text-field>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" :disabled="savingUser" @click="showUserDialog = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="savingUser" @click="submitUser">
          {{ userForm.id ? '保存' : '创建' }}
        </v-btn>
      </template>
    </AppDialog>

    <ConfirmDialog
      v-model="showDeleteUser"
      title="移除账号"
      :subtitle="`移除账号「${deleteUserTarget.username || ''}」后，该用户将无法继续登录，其创建的私有标签内容仍保留并仅管理员可见`"
      icon="mdi-account-remove-outline"
      confirm-text="确认移除"
      :loading="deletingUser"
      @confirm="confirmDeleteUser"
    ></ConfirmDialog>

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
import ConfirmDialog from '@/components/ui/confirm-dialog.vue'
import { formatDateTime } from '@/utils/format'

const EMAIL_RE = /^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$/

export default {
  name: 'SysInfoPage',
  components: { ViewLogTable, PageHeader, AppDialog, ConfirmDialog },
  data () {
    return {
      logged: false,
      currentUser: {},
      tab: 'account',
      authTab: 'login',
      showPassword: false,
      showRegisterPassword: false,
      logging: false,
      registering: false,
      registerError: '',
      registerEnabled: false,
      registerForm: {
        email: '',
        username: '',
        password: '',
        confirmPassword: ''
      },
      user: {
        username: '',
        password: '',
        oldPassword: '',
        newUsername: ''
      },
      // 用户管理
      users: [],
      roleOptions: [
        { title: '普通用户', value: 'user' },
        { title: '管理员', value: 'admin' }
      ],
      showUserDialog: false,
      userForm: { id: 0, username: '', email: '', role: 'user', password: '' },
      userFormError: '',
      savingUser: false,
      showUserPassword: false,
      showDeleteUser: false,
      deleteUserTarget: {},
      deletingUser: false,
      savingRegistration: false,
      // 白名单与站点设置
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
    isAdmin () {
      return this.logged && this.currentUser.role === 'admin'
    },
    headerTitle () {
      if (!this.logged) {
        return '登录 / 注册'
      }
      return this.isAdmin ? '系统管理' : '个人中心'
    },
    headerSubtitle () {
      if (!this.logged) {
        return this.registerEnabled ? '登录账号，或使用邮箱注册新账号' : '登录后可使用文件管理、文本分享与私有标签'
      }
      return this.isAdmin
        ? '账号安全、用户管理、站点参数、数据迁移与 AI 配置'
        : '管理你自己的账号与登录密码'
    },
    statusChips () {
      if (!this.logged) {
        return [{ icon: 'mdi-shield-off-outline', text: '未登录', color: 'warning' }]
      }
      const chips = [
        { icon: 'mdi-shield-check-outline', text: '已登录', color: 'success' },
        { icon: 'mdi-account-outline', text: this.currentUser.username || '用户' }
      ]
      chips.push({
        icon: this.isAdmin ? 'mdi-shield-crown-outline' : 'mdi-account-circle-outline',
        text: this.isAdmin ? '管理员' : '普通用户',
        color: this.isAdmin ? 'deep-purple' : 'primary'
      })
      return chips
    }
  },
  created () {
    this.loadRegisterConfig()
    this.checkLogin()
  },
  methods: {
    formatDateTime,

    toast (message, color = 'success') {
      this.message = message
      this.snackbarColor = color
      this.snackbar = true
    },

    loadRegisterConfig () {
      this.httpGet('/register/config', (json) => {
        if (json.status === 200 && json.data) {
          this.registerEnabled = Boolean(json.data.registerEnabled)
          if (!this.registerEnabled && this.authTab === 'register') {
            this.authTab = 'login'
          }
        }
      })
    },

    checkLogin () {
      this.httpGet('/login/check', (json) => {
        this.logged = json.status === 200
        if (this.logged) {
          this.currentUser = json.data || {}
          if (!this.isAdmin && this.tab !== 'account') {
            this.tab = 'account'
          }
          this.loadAll()
        } else {
          this.currentUser = {}
          this.loadRegisterConfig()
        }
      })
    },

    loadAll () {
      if (!this.isAdmin) {
        return
      }
      this.getWhitelist()
      this.getFileMax()
      this.getInvitationCode()
      this.getAiConfig()
      this.getRegistration()
      this.getUsers()
    },

    /* -------------------- 登录 / 注册 / 退出 -------------------- */
    userLogin () {
      if (!this.user.username || !this.user.password) {
        this.toast('请输入账号与密码', 'warning')
        return
      }

      this.logging = true
      this.httpPost('/login', { username: this.user.username, password: this.user.password }, (json) => {
        this.logging = false

        if (json.data) {
          this.logged = true
          this.currentUser = json.data
          this.user.password = ''
          this.tab = 'account'
          this.toast('登录成功')
          this.loadAll()
        } else {
          this.toast(json.message || '登录失败，请检查账号与密码', 'error')
        }
      })
    },

    submitRegister () {
      if (this.registering) {
        return
      }
      const email = (this.registerForm.email || '').trim()
      const username = (this.registerForm.username || '').trim()
      const password = this.registerForm.password || ''
      if (!EMAIL_RE.test(email)) {
        this.registerError = '请输入正确的邮箱地址'
        return
      }
      if (username.length < 2) {
        this.registerError = '账号长度至少 2 个字符'
        return
      }
      if (password.length < 6) {
        this.registerError = '密码长度不能少于 6 位'
        return
      }
      if (password !== this.registerForm.confirmPassword) {
        this.registerError = '两次输入的密码不一致'
        return
      }
      this.registerError = ''
      this.registering = true
      this.httpPost('/register', { email, username, password }, (json) => {
        if (json.status !== 200 || !json.data) {
          this.registering = false
          this.registerError = json.message || '注册失败，请稍后重试'
          return
        }
        // 注册成功后自动登录
        this.toast('注册成功，正在登录…', 'success')
        this.httpPost('/login', { username, password }, (loginJson) => {
          this.registering = false
          if (loginJson.data) {
            this.logged = true
            this.currentUser = loginJson.data
            this.tab = 'account'
            this.registerForm = { email: '', username: '', password: '', confirmPassword: '' }
            this.toast('注册并登录成功')
            this.loadAll()
          } else {
            this.authTab = 'login'
            this.user.username = username
            this.user.password = password
            this.registerForm = { email: '', username: '', password: '', confirmPassword: '' }
            this.registerError = ''
            this.toast('注册成功，请登录', 'success')
          }
        })
      })
    },

    logout () {
      this.httpPost('/logout', null, () => {
        this.logged = false
        this.currentUser = {}
        this.tab = 'account'
        this.authTab = 'login'
        this.users = []
        this.items = []
        this.user.password = ''
        this.user.oldPassword = ''
        this.user.newUsername = ''
        this.toast('已退出登录')
        this.loadRegisterConfig()
      })
    },

    updatePassword () {
      if (!this.user.password || !this.user.oldPassword) {
        this.toast('请填写旧密码与新密码', 'warning')
        return
      }
      this.httpPost('/user/change/password', {
        oldPassword: this.user.oldPassword,
        password: this.user.password,
        newUsername: this.user.newUsername
      }, (json) => {
        if (json.status === 200 && json.data) {
          this.toast('修改成功，请重新登录')
          this.logged = false
          this.currentUser = {}
          this.user.newUsername = ''
          this.user.oldPassword = ''
          this.user.password = ''
          this.loadRegisterConfig()
        } else {
          this.toast(json.message || '修改失败，请检查旧密码', 'error')
        }
      })
    },

    /* -------------------- 用户管理（管理员） -------------------- */
    getUsers () {
      this.httpGet('/admin/users', (json) => {
        if (json.status === 200 && Array.isArray(json.data)) {
          this.users = json.data
        }
      })
    },

    openUserCreate () {
      this.userForm = { id: 0, username: '', email: '', role: 'user', password: '' }
      this.userFormError = ''
      this.showUserDialog = true
    },

    openUserEdit (u) {
      this.userForm = {
        id: u.id,
        username: u.username,
        email: u.email || '',
        role: u.role || 'user',
        password: ''
      }
      this.userFormError = ''
      this.showUserDialog = true
    },

    submitUser () {
      if (this.savingUser) {
        return
      }
      const isEdit = !!this.userForm.id
      const username = (this.userForm.username || '').trim()
      const email = (this.userForm.email || '').trim()
      const password = this.userForm.password || ''
      if (!isEdit && username.length < 2) {
        this.userFormError = '账号长度至少 2 个字符'
        return
      }
      if (email && !EMAIL_RE.test(email)) {
        this.userFormError = '邮箱格式不正确'
        return
      }
      if (!isEdit && !email) {
        this.userFormError = '请填写邮箱'
        return
      }
      if ((!isEdit || password) && password.length < 6) {
        this.userFormError = isEdit ? '新密码至少 6 位，留空则不修改' : '初始密码至少 6 位'
        return
      }
      this.userFormError = ''
      this.savingUser = true
      const url = isEdit ? '/admin/users/update' : '/admin/users/create'
      const payload = isEdit
        ? { id: this.userForm.id, email, role: this.userForm.role, password }
        : { username, email, password, role: this.userForm.role }
      this.httpPost(url, payload, (json) => {
        this.savingUser = false
        if (json.status === 200) {
          this.showUserDialog = false
          this.toast(isEdit ? '用户信息已更新' : '账号已创建')
          this.getUsers()
          if (isEdit && this.userForm.id === this.currentUser.id) {
            this.checkLogin()
          }
        } else {
          this.userFormError = json.message || '操作失败，请稍后重试'
        }
      })
    },

    askDeleteUser (u) {
      if (u.id === this.currentUser.id) {
        this.toast('不能移除当前登录的账号', 'warning')
        return
      }
      this.deleteUserTarget = u
      this.showDeleteUser = true
    },

    confirmDeleteUser () {
      if (this.deletingUser) {
        return
      }
      this.deletingUser = true
      this.httpPost('/admin/users/delete', { id: this.deleteUserTarget.id }, (json) => {
        this.deletingUser = false
        this.showDeleteUser = false
        if (json.status === 200) {
          this.toast('账号已移除')
          this.getUsers()
        } else {
          this.toast(json.message || '移除失败', 'error')
        }
      })
    },

    getRegistration () {
      this.httpGet('/admin/registration', (json) => {
        if (json.status === 200 && json.data) {
          this.registerEnabled = Boolean(json.data.enabled)
        }
      })
    },

    saveRegistration () {
      if (this.savingRegistration) {
        return
      }
      this.savingRegistration = true
      this.httpPost('/admin/registration', { enabled: this.registerEnabled }, (json) => {
        this.savingRegistration = false
        if (json.status === 200) {
          this.toast(this.registerEnabled ? '已开放用户注册' : '已关闭用户注册')
          this.getRegistration()
        } else {
          this.toast(json.message || '保存失败', 'error')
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

      this.httpPost('/admin/ai/save', { configMessage: this.aiConfig }, (json) => {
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
      this.httpPost('/admin/ai/invitation', null, (json) => {
        if (json.status === 200) {
          this.toast('邀请码已生成')
          this.getInvitationCode()
        } else {
          this.toast(json.message || '生成失败', 'error')
        }
      })
    },

    getInvitationCode () {
      this.httpGet('/admin/ai/invitation/list', (json) => {
        this.invitationCodeList = json.status === 200 ? (json.data || []) : []
      })
    },

    deleteAICode (item) {
      this.httpPost('/admin/ai/invitation/delete', item, (json) => {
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

.whitelist,
.user-list {
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 12px;
  overflow: hidden;
}

.whitelist :deep(.v-list-item),
.user-list :deep(.v-list-item) {
  border-bottom: 1px solid rgba(var(--v-border-color), 0.6);
}

.whitelist :deep(.v-list-item:last-child),
.user-list :deep(.v-list-item:last-child) {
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

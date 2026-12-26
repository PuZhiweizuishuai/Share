<template>
  <div
    class="page-shell file-manager-page"
    @dragenter.prevent="onDragEnter"
    @dragover.prevent="onDragOver"
    @dragleave.prevent="onDragLeave"
    @drop.prevent="onDrop"
  >
    <div class="drive-shell">
      <!-- 拖拽上传提示层 -->
      <div v-if="dragActive" class="drop-overlay">
        <div class="drop-overlay__box">
          <v-icon icon="mdi-cloud-upload-outline" size="44" color="primary"></v-icon>
          <div class="drop-overlay__title">释放文件，上传到「{{ currentFolderName }}」</div>
          <div class="drop-overlay__sub">支持同时拖入多个文件</div>
        </div>
      </div>

      <!-- 顶部栏：标题、容量与主操作 -->
      <header class="drive-topbar">
        <div class="drive-topbar__brand">
          <v-avatar class="drive-brand-icon" color="primary" variant="tonal" rounded="lg" size="42">
            <v-icon icon="mdi-folder-multiple-outline" size="22"></v-icon>
          </v-avatar>
          <div class="drive-topbar__titles">
            <h1 class="drive-topbar__title">文件管理</h1>
            <div class="drive-topbar__sub">像网盘一样整理、搜索、打标签与分享你的文件</div>
          </div>
        </div>

        <div class="drive-topbar__stats">
          <div
            v-if="useSize"
            class="storage-meter"
            :title="availableDisk ? `已用 ${useSize}，剩余 ${availableDisk}` : `已用 ${useSize}`"
          >
            <div class="storage-meter__head">
              <span class="storage-meter__used">
                <v-icon icon="mdi-database-outline" size="14"></v-icon>
                已用 {{ useSize }}
              </span>
              <span v-if="availableDisk" class="storage-meter__avail">剩余 {{ availableDisk }}</span>
            </div>
            <v-progress-linear
              :model-value="storagePercent"
              height="4"
              rounded
              color="primary"
              bg-color="surface-variant"
            ></v-progress-linear>
          </div>
          <div class="topbar-chips">
            <v-chip
              v-if="tags.length"
              size="small"
              variant="tonal"
              color="purple"
              prepend-icon="mdi-tag-multiple-outline"
            >
              {{ tags.length }} 个标签
            </v-chip>
            <v-chip
              size="small"
              variant="tonal"
              color="primary"
              prepend-icon="mdi-file-multiple-outline"
            >
              当前 {{ total }} 个文件
            </v-chip>
          </div>
        </div>

        <div class="drive-topbar__actions">
          <v-btn v-if="canUpload" variant="tonal" color="primary" prepend-icon="mdi-folder-plus-outline" aria-label="新建文件夹" @click="openFolderCreate">
            <span class="d-none d-sm-inline">新建文件夹</span>
          </v-btn>
          <v-btn v-if="canUpload" variant="flat" color="primary" prepend-icon="mdi-cloud-upload-outline" :loading="uploading" @click="chooseFiles">
            上传文件
          </v-btn>
          <v-tooltip text="刷新" location="bottom">
            <template #activator="{ props }">
              <v-btn
                v-bind="props"
                icon="mdi-refresh"
                variant="text"
                aria-label="刷新"
                :loading="loading"
                @click="refresh"
              ></v-btn>
            </template>
          </v-tooltip>
          <input ref="fileInput" type="file" multiple style="display: none" @change="onFilesPicked" />
        </div>
      </header>

      <div v-if="uploading" class="upload-progress">
        <v-progress-linear indeterminate color="primary" height="4" class="upload-progress__bar"></v-progress-linear>
        <span class="text-caption text-medium-emphasis">正在上传文件，请稍候…</span>
      </div>

      <div class="drive-body">
        <!-- 侧边栏：视图入口与标签筛选 -->
        <aside class="drive-sidebar">
          <div class="sidebar-block sidebar-block--location">
            <div class="sidebar-title">位置</div>
            <v-list nav density="compact" class="sidebar-list">
              <v-list-item
                :active="isRootView"
                color="primary"
                rounded="lg"
                @click="goRoot"
              >
                <template #prepend>
                  <v-icon icon="mdi-folder-multiple-outline" size="20"></v-icon>
                </template>
                <v-list-item-title class="sidebar-item-title">全部文件</v-list-item-title>
              </v-list-item>
              <v-list-item
                :active="quickFilter === 'shared'"
                color="purple"
                rounded="lg"
                @click="toggleQuick('shared')"
              >
                <template #prepend>
                  <v-icon icon="mdi-share-variant-outline" size="20"></v-icon>
                </template>
                <v-list-item-title class="sidebar-item-title">已共享</v-list-item-title>
              </v-list-item>
              <v-list-item
                :active="quickFilter === 'untagged'"
                color="secondary"
                rounded="lg"
                @click="toggleQuick('untagged')"
              >
                <template #prepend>
                  <v-icon icon="mdi-tag-off-outline" size="20"></v-icon>
                </template>
                <v-list-item-title class="sidebar-item-title">未标签</v-list-item-title>
              </v-list-item>
            </v-list>

            <!-- 文件夹目录树：可逐级展开，只显示文件夹（不显示文件） -->
            <div class="folder-tree" role="tree" aria-label="文件夹目录">
              <div v-if="sidebarFoldersLoading && !sidebarFolders.length" class="folder-tree__loading">
                <span v-for="i in 3" :key="i" class="folder-tree__skeleton" :style="{ width: `${82 - i * 14}%` }"></span>
              </div>
              <template v-else>
                <div
                  v-for="row in sidebarRows"
                  :key="row.id"
                  class="folder-tree-row"
                  :class="{ 'folder-tree-row--active': row.isActive }"
                  :style="{ paddingLeft: `${4 + row.depth * 14}px` }"
                  role="treeitem"
                  :aria-level="row.depth + 1"
                  :aria-selected="row.isActive"
                  :aria-expanded="row.hasChildren ? row.isExpanded : undefined"
                  tabindex="0"
                  :title="row.path"
                  @click="openSidebarFolder(row)"
                  @keydown.enter.prevent="openSidebarFolder(row)"
                  @keydown.space.prevent="openSidebarFolder(row)"
                  @keydown.right.prevent="onTreeExpandKey(row)"
                  @keydown.left.prevent="onTreeCollapseKey(row)"
                >
                  <button
                    v-if="row.hasChildren"
                    type="button"
                    class="folder-tree-row__arrow"
                    :aria-label="row.isExpanded ? `折叠 ${row.name}` : `展开 ${row.name}`"
                    :aria-expanded="row.isExpanded"
                    tabindex="-1"
                    @click.stop="toggleSidebarFolder(row.id)"
                  >
                    <v-icon :icon="row.isExpanded ? 'mdi-chevron-down' : 'mdi-chevron-right'" size="18"></v-icon>
                  </button>
                  <span v-else class="folder-tree-row__arrow folder-tree-row__arrow--empty" aria-hidden="true"></span>
                  <v-icon
                    class="folder-tree-row__icon"
                    :icon="row.isExpanded ? 'mdi-folder-open' : 'mdi-folder'"
                    color="#F9A825"
                    size="18"
                  ></v-icon>
                  <span class="folder-tree-row__name">{{ row.name }}</span>
                </div>
                <div v-if="!sidebarRows.length" class="folder-tree__empty">还没有文件夹</div>
              </template>
            </div>
          </div>

          <div class="sidebar-block">
            <div class="sidebar-title sidebar-title--row">
              <span>标签</span>
              <v-btn
                v-if="loggedIn"
                icon="mdi-plus"
                size="x-small"
                variant="tonal"
                color="primary"
                aria-label="新建标签"
                @click="openTagCreate"
              ></v-btn>
            </div>

            <div v-if="tags.length" class="tag-list">
              <div
                v-for="tag in tags"
                :key="tag.id"
                class="tag-filter"
                role="button"
                tabindex="0"
                :aria-pressed="tagFilter.includes(tag.id)"
                :class="{
                  'tag-filter--active': tagFilter.includes(tag.id),
                  'tag-filter--inactive': tagFilter.length > 0 && !tagFilter.includes(tag.id)
                }"
                @click="toggleTagFilter(tag.id)"
                @keydown.enter.prevent="toggleTagFilter(tag.id)"
                @keydown.space.prevent="toggleTagFilter(tag.id)"
              >
                <span class="tag-filter__dot" :style="{ background: tag.color }"></span>
                <v-icon v-if="tag.private" icon="mdi-lock-outline" size="12" class="tag-filter__lock"></v-icon>
                <span class="tag-filter__name" :title="tag.name">{{ tag.name }}</span>
                <span
                  class="tag-filter__count"
                  :title="`${tag.fileCount} 个文件（含文件夹内文件）${tag.folderCount ? ` · ${tag.folderCount} 个文件夹` : ''}`"
                >{{ tag.fileCount }}</span>
                <v-menu v-if="loggedIn" location="bottom end" @click.stop>
                  <template #activator="{ props }">
                    <v-btn
                      v-bind="props"
                      icon="mdi-dots-horizontal"
                      size="x-small"
                      variant="text"
                      density="compact"
                      aria-label="标签操作"
                      @click.stop
                    ></v-btn>
                  </template>
                  <v-list density="compact" min-width="120">
                    <v-list-item prepend-icon="mdi-pencil-outline" title="编辑" @click="openTagEdit(tag)"></v-list-item>
                    <v-list-item prepend-icon="mdi-delete-outline" title="删除" base-color="error" @click="openTagDelete(tag)"></v-list-item>
                  </v-list>
                </v-menu>
              </div>
            </div>
            <div v-else class="sidebar-empty">
              <span>暂无标签</span>
              <v-btn v-if="loggedIn" variant="text" size="x-small" color="primary" @click="openTagCreate">创建一个</v-btn>
            </div>
          </div>
        </aside>

        <!-- 主区域 -->
        <section class="drive-main" @contextmenu.prevent="onBlankCtx">
          <!-- 面包屑与搜索 -->
          <div class="drive-toolbar">
            <div class="drive-toolbar__path">
              <template v-if="isGlobalScope">
                <v-icon icon="mdi-magnify" size="18" color="primary"></v-icon>
                <span class="path-current">{{ globalScopeLabel }}</span>
              </template>
              <template v-else>
                <template v-for="(node, idx) in breadcrumb" :key="node.id">
                  <v-icon v-if="idx > 0" icon="mdi-chevron-right" size="16" class="path-sep"></v-icon>
                  <button
                    type="button"
                    class="path-node"
                    :class="{
                      'path-node--current': idx === breadcrumb.length - 1,
                      'path-node--drop': dropFolderId === node.id && (dragIds.length > 0 || dragActive)
                    }"
                    :disabled="idx === breadcrumb.length - 1"
                    @click="openFolder(node.id)"
                    @dragover.prevent="onFolderDragOver($event, node)"
                    @dragleave="onFolderDragLeave(node)"
                    @drop.prevent.stop="onFolderDrop($event, node)"
                  >{{ node.name }}</button>
                </template>
              </template>
            </div>
            <div class="drive-toolbar__actions">
              <v-text-field
                v-model="keyword"
                class="drive-search"
                placeholder="搜索文件名、标签…"
                prepend-inner-icon="mdi-magnify"
                density="compact"
                variant="solo-filled"
                flat
                hide-details
                rounded="lg"
                bg-color="surface-light"
                clearable
                @update:model-value="onKeywordInput"
              ></v-text-field>
            </div>
          </div>

          <div class="drive-filters">
            <v-select
              v-model="typeFilter"
              :items="typeOptions"
              label="类型"
              prepend-inner-icon="mdi-filter-variant"
              density="compact"
              variant="outlined"
              rounded="lg"
              hide-details
              class="filter-select"
              @update:model-value="onFilterChange"
            ></v-select>
            <v-select
              v-model="sortValue"
              :items="sortOptions"
              label="排序"
              prepend-inner-icon="mdi-sort-variant"
              density="compact"
              variant="outlined"
              rounded="lg"
              hide-details
              class="filter-select filter-select--sort"
              @update:model-value="onSortChange"
            ></v-select>
            <v-spacer></v-spacer>
            <v-btn-toggle
              v-model="viewMode"
              class="view-toggle"
              mandatory
              density="compact"
              variant="tonal"
              rounded="lg"
              color="primary"
              @update:model-value="onViewModeChange"
            >
              <v-btn value="list" icon="mdi-view-list-outline" size="small" aria-label="列表视图"></v-btn>
              <span>&nbsp;</span>
              <v-btn value="grid" icon="mdi-view-grid-outline" size="small" aria-label="网格视图"></v-btn>
            </v-btn-toggle>
          </div>

          <!-- 当前生效的筛选条件 -->
          <div v-if="activeFilterChips.length" class="active-filters">
            <v-chip
              v-for="chip in activeFilterChips"
              :key="chip.key"
              size="small"
              :color="chip.color || 'primary'"
              variant="tonal"
              closable
              @click:close="removeActiveFilter(chip.key)"
            >
              {{ chip.label }}
            </v-chip>
            <v-btn
              variant="text"
              size="small"
              color="primary"
              prepend-icon="mdi-filter-remove-outline"
              @click="clearFilters"
            >
              清除全部
            </v-btn>
          </div>

          <!-- 批量操作栏 -->
          <transition name="fade">
            <div v-if="selectedIds.length" class="batch-bar">
              <span class="batch-bar__text">已选择 <strong>{{ selectedIds.length }}</strong> 项</span>
              <v-spacer></v-spacer>
              <v-btn size="small" variant="tonal" color="primary" prepend-icon="mdi-folder-move-outline" @click="openBatchMove">移动到</v-btn>
              <v-btn v-if="loggedIn" size="small" variant="tonal" color="primary" prepend-icon="mdi-tag-plus-outline" @click="openBatchTags">加标签</v-btn>
              <v-btn size="small" variant="tonal" color="error" prepend-icon="mdi-delete-outline" @click="openBatchDelete">删除</v-btn>
              <v-btn size="small" variant="text" @click="clearSelection">取消选择</v-btn>
            </div>
          </transition>

          <!-- 加载骨架 -->
          <div v-if="loading && files.length === 0 && folders.length === 0" class="py-2 mt-2">
            <v-skeleton-loader v-for="i in 5" :key="i" type="list-item-avatar-two-line" class="mb-2"></v-skeleton-loader>
          </div>

          <template v-else>
            <!-- 文件夹区域 -->
            <div v-if="showFolders && folders.length" class="folder-section">
              <div class="section-title">
                文件夹<span class="section-title__count">{{ folders.length }}</span>
              </div>
              <div class="folder-grid">
                <v-card
                  v-for="folder in folders"
                  :key="`folder-${folder.id}`"
                  class="folder-tile"
                  :class="{ 'folder-tile--drop': dropFolderId === folder.id && (dragIds.length > 0 || dragActive) }"
                  variant="flat"
                  border
                  @contextmenu.prevent.stop="openCtx($event, 'folder', folder)"
                  @dragover.prevent="onFolderDragOver($event, folder)"
                  @dragleave="onFolderDragLeave(folder)"
                  @drop.prevent.stop="onFolderDrop($event, folder)"
                >
                  <div class="folder-tile__main" @click="openFolder(folder.id)">
                    <v-avatar color="amber-lighten-5" rounded="lg" size="42" variant="flat">
                      <v-icon icon="mdi-folder" color="#F9A825" size="24"></v-icon>
                    </v-avatar>
                    <div class="folder-tile__info">
                      <div class="folder-tile__name" :title="folder.name">
                        {{ folder.name }}
                        <v-icon v-if="folderIsPrivate(folder)" icon="mdi-lock-outline" size="13" class="folder-tile__lock" title="私有文件夹：内容仅自己可见"></v-icon>
                      </div>
                      <div class="folder-tile__meta">
                        {{ folder.fileCount }} 个文件<template v-if="folder.totalSize > 0"> · {{ formatSize(folder.totalSize) }}</template><template v-if="folder.folderCount > 0"> · {{ folder.folderCount }} 个文件夹</template>
                      </div>
                      <div v-if="folder.tags && folder.tags.length" class="tag-chips folder-tile__tags">
                        <span
                          v-for="tag in folder.tags.slice(0, 3)"
                          :key="tag.id"
                          class="tag-chip"
                          :style="tagChipStyle(tag)"
                          :title="tag.inherited ? `继承自上级文件夹：${tag.name}` : tag.name"
                        >
                          <v-icon v-if="tag.private" icon="mdi-lock-outline" size="10"></v-icon><v-icon v-else-if="tag.inherited" icon="mdi-folder-outline" size="10"></v-icon>{{ tag.name }}
                        </span>
                        <span v-if="folder.tags.length > 3" class="tag-chip tag-chip--more">+{{ folder.tags.length - 3 }}</span>
                      </div>
                    </div>
                  </div>
                  <v-menu location="bottom end">
                    <template #activator="{ props }">
                      <v-btn
                        v-bind="props"
                        icon="mdi-dots-vertical"
                        variant="text"
                        size="small"
                        density="comfortable"
                        aria-label="文件夹操作"
                        @click.stop
                      ></v-btn>
                    </template>
                    <v-list density="compact" min-width="150">
                      <v-list-item prepend-icon="mdi-folder-open-outline" title="打开" @click="openFolder(folder.id)"></v-list-item>
                      <v-list-item prepend-icon="mdi-pencil-outline" title="重命名" @click="openFolderRename(folder)"></v-list-item>
                      <v-list-item prepend-icon="mdi-folder-move-outline" title="移动到" @click="openFolderMove(folder)"></v-list-item>
                      <v-list-item v-if="loggedIn" prepend-icon="mdi-tag-multiple-outline" title="设置标签" @click="openFolderTags(folder)"></v-list-item>
                      <v-divider class="my-1"></v-divider>
                      <v-list-item prepend-icon="mdi-delete-outline" title="删除" base-color="error" @click="openFolderDelete(folder)"></v-list-item>
                    </v-list>
                  </v-menu>
                </v-card>
              </div>
            </div>

            <!-- 文件列表视图 -->
            <div v-if="files.length && viewMode === 'list'" class="file-table">
              <div class="file-table__head">
                <v-checkbox-btn
                  :model-value="allSelected"
                  :indeterminate="someSelected"
                  color="primary"
                  density="compact"
                  aria-label="全选"
                  @update:model-value="toggleSelectAll"
                ></v-checkbox-btn>
                <span>名称</span>
                <span class="col-tags">标签</span>
                <span class="col-size">大小</span>
                <span class="col-time">上传时间</span>
                <span class="col-actions">操作</span>
              </div>
              <div class="file-rows">
                <div
                  v-for="item in files"
                  :key="item.id"
                  class="file-tr"
                  :class="{ 'file-tr--selected': selectedIds.includes(item.id) }"
                  draggable="true"
                  @click="onRowClick($event, item)"
                  @dblclick="onRowDblClick($event, item)"
                  @contextmenu.prevent.stop="openCtx($event, 'file', item)"
                  @dragstart="onDragStart($event, item)"
                  @dragend="onDragEnd"
                >
                  <v-checkbox-btn
                    :model-value="selectedIds.includes(item.id)"
                    color="primary"
                    density="compact"
                    :aria-label="`选择 ${item.uploadFilename}`"
                    @update:model-value="toggleSelect(item.id)"
                  ></v-checkbox-btn>
                  <div class="file-name-cell">
                    <v-avatar :style="fileIconStyle(item.uploadFilename)" size="38" rounded="lg" variant="flat">
                      <v-icon :icon="fileMeta(item.uploadFilename).icon" size="20"></v-icon>
                    </v-avatar>
                    <div class="file-name-cell__body">
                      <div class="file-name-cell__name" :title="item.uploadFilename">{{ item.uploadFilename }}</div>
                      <div class="file-name-cell__sub">
                        <v-chip
                          v-if="item.publicUser"
                          size="x-small"
                          color="purple"
                          variant="tonal"
                          prepend-icon="mdi-share-variant-outline"
                          class="file-chip file-chip--clickable"
                          @click="showShareStatus(item)"
                        >已共享</v-chip>
                        <v-chip
                          v-if="item.haveUserSeeKey"
                          size="x-small"
                          color="warning"
                          variant="tonal"
                          prepend-icon="mdi-lock-outline"
                          class="file-chip"
                        >加密</v-chip>
                        <span v-if="isGlobalScope" class="file-folder-hint">
                          <v-icon :icon="item.folderName ? 'mdi-folder-outline' : 'mdi-home-outline'" size="12"></v-icon>
                          {{ item.folderName || '根目录' }}
                        </span>
                        <span class="file-meta-mobile">{{ formatSize(item.size) }} · {{ formatDateTime(item.createTime) }}</span>
                      </div>
                    </div>
                  </div>
                  <div class="col-tags">
                    <div v-if="item.tags && item.tags.length" class="tag-chips">
                      <span
                        v-for="tag in item.tags.slice(0, 3)"
                        :key="tag.id"
                        class="tag-chip"
                        :style="tagChipStyle(tag)"
                        :title="tag.inherited ? `继承自文件夹：${tag.name}` : tag.name"
                      >
                        <v-icon v-if="tag.private" icon="mdi-lock-outline" size="10"></v-icon><v-icon v-else-if="tag.inherited" icon="mdi-folder-outline" size="10"></v-icon>{{ tag.name }}
                      </span>
                      <span v-if="item.tags.length > 3" class="tag-chip tag-chip--more">+{{ item.tags.length - 3 }}</span>
                    </div>
                    <span v-else class="text-medium-emphasis text-caption">—</span>
                  </div>
                  <div class="col-size">{{ formatSize(item.size) }}</div>
                  <div class="col-time">{{ formatShortDateTime(item.createTime) }}</div>
                  <div class="col-actions">
                    <v-tooltip text="预览">
                      <template #activator="{ props }">
                        <v-btn
                          v-bind="props"
                          icon="mdi-eye-outline"
                          variant="text"
                          size="small"
                          density="comfortable"
                          color="primary"
                          aria-label="预览"
                          :href="inlineUrl(item)"
                          target="_blank"
                          rel="noopener noreferrer"
                        ></v-btn>
                      </template>
                    </v-tooltip>
                    <v-tooltip text="下载">
                      <template #activator="{ props }">
                        <v-btn
                          v-bind="props"
                          icon="mdi-download-outline"
                          variant="text"
                          size="small"
                          density="comfortable"
                          color="success"
                          aria-label="下载"
                          :href="attachmentUrl(item)"
                          target="_blank"
                          rel="noopener noreferrer"
                        ></v-btn>
                      </template>
                    </v-tooltip>
                    <FileActionsMenu
                      :item="item"
                      :show-share-btn="showShareBtn"
                      :can-manage-tags="loggedIn"
                      @share="openShareDialog"
                      @status="showShareStatus"
                      @rename="openRenameDialog"
                      @move="openFileMove"
                      @tags="openFileTags"
                      @delete="openDeleteDialog"
                    ></FileActionsMenu>
                  </div>
                </div>
              </div>
            </div>

            <!-- 文件网格视图 -->
            <div v-if="files.length && viewMode === 'grid'" class="file-grid">
              <v-card
                v-for="item in files"
                :key="item.id"
                class="file-tile"
                :class="{ 'file-tile--selected': selectedIds.includes(item.id) }"
                variant="flat"
                border
                draggable="true"
                @click="onRowClick($event, item)"
                @dblclick="onRowDblClick($event, item)"
                @contextmenu.prevent.stop="openCtx($event, 'file', item)"
                @dragstart="onDragStart($event, item)"
                @dragend="onDragEnd"
              >
                <div class="file-tile__top">
                  <v-checkbox-btn
                    :model-value="selectedIds.includes(item.id)"
                    color="primary"
                    density="compact"
                    :aria-label="`选择 ${item.uploadFilename}`"
                    @update:model-value="toggleSelect(item.id)"
                  ></v-checkbox-btn>
                  <FileActionsMenu
                    :item="item"
                    :show-share-btn="showShareBtn"
                    :can-manage-tags="loggedIn"
                    @share="openShareDialog"
                    @status="showShareStatus"
                    @rename="openRenameDialog"
                    @move="openFileMove"
                    @tags="openFileTags"
                    @delete="openDeleteDialog"
                  ></FileActionsMenu>
                </div>
                <div class="file-tile__body">
                  <v-avatar :style="fileIconStyle(item.uploadFilename)" size="56" rounded="lg" variant="flat">
                    <v-icon :icon="fileMeta(item.uploadFilename).icon" size="30"></v-icon>
                  </v-avatar>
                  <div class="file-tile__name" :title="item.uploadFilename">{{ middleEllipsis(item.uploadFilename, 32, 15, 11) }}</div>
                  <div class="file-tile__meta">{{ formatSize(item.size) }} · {{ formatShortDateTime(item.createTime) }}</div>
                  <div v-if="item.tags && item.tags.length" class="tag-chips tag-chips--center">
                    <span
                      v-for="tag in item.tags.slice(0, 2)"
                      :key="tag.id"
                      class="tag-chip"
                      :style="tagChipStyle(tag)"
                      :title="tag.inherited ? `继承自文件夹：${tag.name}` : tag.name"
                    >
                      <v-icon v-if="tag.private" icon="mdi-lock-outline" size="10"></v-icon><v-icon v-else-if="tag.inherited" icon="mdi-folder-outline" size="10"></v-icon>{{ tag.name }}
                    </span>
                    <span v-if="item.tags.length > 2" class="tag-chip tag-chip--more">+{{ item.tags.length - 2 }}</span>
                  </div>
                </div>
                <div class="file-tile__foot">
                  <v-chip
                    v-if="item.publicUser"
                    size="x-small"
                    color="purple"
                    variant="tonal"
                    prepend-icon="mdi-share-variant-outline"
                    class="file-chip file-chip--clickable"
                    @click="showShareStatus(item)"
                  >已共享</v-chip>
                  <v-chip
                    v-if="item.haveUserSeeKey"
                    size="x-small"
                    color="warning"
                    variant="tonal"
                    prepend-icon="mdi-lock-outline"
                    class="file-chip"
                  >加密</v-chip>
                  <v-spacer></v-spacer>
                  <v-btn
                    icon="mdi-eye-outline"
                    variant="text"
                    size="x-small"
                    density="comfortable"
                    color="primary"
                    aria-label="预览"
                    :href="inlineUrl(item)"
                    target="_blank"
                    rel="noopener noreferrer"
                  ></v-btn>
                  <v-btn
                    icon="mdi-download-outline"
                    variant="text"
                    size="x-small"
                    density="comfortable"
                    color="success"
                    aria-label="下载"
                    :href="attachmentUrl(item)"
                    target="_blank"
                    rel="noopener noreferrer"
                  ></v-btn>
                </div>
              </v-card>
            </div>

            <!-- 空状态 -->
            <EmptyState
              v-if="!loading && foldersEmptyForView && files.length === 0"
              class="mt-4"
              :icon="emptyIcon"
              :title="emptyTitle"
              :subtitle="emptySubtitle"
            >
              <template v-if="isGlobalScope || hasActiveFilter">
                <v-btn variant="tonal" color="primary" prepend-icon="mdi-filter-remove-outline" @click="clearFilters">
                  清除筛选条件
                </v-btn>
              </template>
              <template v-else-if="canUpload">
                <div class="d-flex flex-wrap justify-center ga-2">
                  <v-btn variant="flat" color="primary" prepend-icon="mdi-cloud-upload-outline" @click="chooseFiles">
                    上传文件
                  </v-btn>
                  <v-btn variant="tonal" color="primary" prepend-icon="mdi-folder-plus-outline" @click="openFolderCreate">
                    新建文件夹
                  </v-btn>
                </div>
              </template>
            </EmptyState>

            <!-- 分页 -->
            <div v-if="pageCount > 1" class="pagination-bar">
              <span class="pagination-bar__info">共 {{ total }} 个文件</span>
              <v-pagination v-model="page" :length="pageCount" density="comfortable" @update:model-value="pageChange"></v-pagination>
            </div>
          </template>
        </section>
      </div>
    </div>

    <!-- 新建 / 重命名文件夹 -->
    <AppDialog
      v-model="showFolderDialog" content-class="fm-dialog"
      :title="folderDialogMode === 'create' ? '新建文件夹' : '重命名文件夹'"
      :subtitle="folderDialogMode === 'create' ? '文件夹会创建在当前目录下' : '修改后立即生效'"
      :icon="folderDialogMode === 'create' ? 'mdi-folder-plus-outline' : 'mdi-folder-edit-outline'"
      max-width="460"
    >
      <v-text-field
        v-model="folderName"
        label="文件夹名称"
        prepend-inner-icon="mdi-folder-outline"
        clearable
        maxlength="100"
        :error-messages="folderError"
        @keyup.enter="submitFolderDialog"
      ></v-text-field>
      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" :disabled="folderSaving" @click="showFolderDialog = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="folderSaving" @click="submitFolderDialog">
          {{ folderDialogMode === 'create' ? '创建' : '保存' }}
        </v-btn>
      </template>
    </AppDialog>

    <!-- 重命名文件 -->
    <AppDialog v-model="showRename" content-class="fm-dialog" title="重命名文件" subtitle="修改后立即生效，不影响文件内容" icon="mdi-pencil-outline" max-width="480">
      <v-sheet class="target-box mb-4" color="surface-light">
        <v-avatar :style="fileIconStyle(renameTarget.uploadFilename)" size="34" rounded="lg" variant="flat">
          <v-icon size="18" :icon="fileMeta(renameTarget.uploadFilename).icon"></v-icon>
        </v-avatar>
        <span class="target-box__text">{{ renameTarget.uploadFilename }}</span>
      </v-sheet>
      <v-text-field
        v-model="newName"
        label="新文件名"
        prepend-inner-icon="mdi-rename-box"
        clearable
        :error-messages="renameError"
        @keyup.enter="submitRename"
      ></v-text-field>
      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" :disabled="renaming" @click="showRename = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="renaming" @click="submitRename">保存</v-btn>
      </template>
    </AppDialog>

    <!-- 移动对话框（文件 / 批量 / 文件夹共用） -->
    <MoveDialog
      v-model="showMoveDialog"
    content-class="fm-dialog"
      :folders="folderTree"
      :disabled-ids="moveDisabledIds"
      :initial-folder-id="moveInitialFolderId"
      :target-name="moveTargetName"
      :target-icon="moveTargetIcon"
      :title="moveTitle"
      :subtitle="moveContext.type === 'folder' ? '选择新的上级文件夹' : '选择目标文件夹，文件将移动到该目录下'"
      :loading="moving"
      @confirm="confirmMove"
    ></MoveDialog>

    <!-- 标签选择 / 批量添加标签（文件与文件夹共用） -->
    <TagAssignDialog
      v-model="showTagAssign"
    content-class="fm-dialog"
      :tags="tags"
      :initial-tag-ids="tagAssignInitial"
      :mode="tagAssignMode"
      :target-label="tagAssignLabel"
      :target-icon="tagAssignIcon"
      :title="tagAssignTitle"
      :subtitle="tagAssignSubtitle"
      :loading="tagging"
      :allow-private="loggedIn"
      :create-tag="createTagQuick"
      @confirm="confirmTagAssign"
    ></TagAssignDialog>

    <!-- 新建 / 编辑标签 -->
    <AppDialog
      v-model="showTagForm" content-class="fm-dialog"
      :title="tagForm.id ? '编辑标签' : '新建标签'"
      subtitle="标签可用于跨目录分类和快速筛选文件，私有标签仅自己可见"
      icon="mdi-tag-multiple-outline"
      max-width="460"
    >
      <v-text-field
        v-model="tagForm.name"
        label="标签名称"
        prepend-inner-icon="mdi-tag-outline"
        maxlength="50"
        :error-messages="tagError"
        @keyup.enter="submitTagForm"
      ></v-text-field>
      <div class="mt-3">
        <div class="text-caption text-medium-emphasis mb-2">标签颜色</div>
        <div class="tag-colors">
          <button
            v-for="color in tagPalette"
            :key="color"
            type="button"
            class="color-dot"
            :class="{ 'color-dot--active': tagForm.color === color }"
            :style="{ background: color }"
            :aria-label="`选择颜色 ${color}`"
            @click="tagForm.color = color"
          ></button>
        </div>
      </div>
      <v-switch
        v-if="loggedIn && !tagForm.id"
        v-model="tagForm.private"
        class="mt-3"
        color="primary"
        inset
        hide-details
        label="私有标签（仅自己可见，带有该标签的文件其他人不可读）"
      ></v-switch>
      <div v-else-if="tagForm.id && tagForm.private" class="text-caption text-medium-emphasis mt-3 d-flex align-center ga-1">
        <v-icon icon="mdi-lock-outline" size="14"></v-icon>
        这是一个私有标签，仅你和管理员可见
      </div>
      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" :disabled="tagSaving" @click="showTagForm = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="tagSaving" @click="submitTagForm">
          {{ tagForm.id ? '保存' : '创建' }}
        </v-btn>
      </template>
    </AppDialog>

    <!-- 删除确认 -->
    <ConfirmDialog
      v-model="showDeleteDialog"
      title="删除文件"
      :subtitle="deleteSubtitle"
      icon="mdi-delete-alert-outline"
      confirm-text="确认删除"
      :loading="deleting"
      @confirm="deleteFile"
    ></ConfirmDialog>

    <ConfirmDialog
      v-model="showBatchDelete"
      title="批量删除文件"
      :subtitle="`将永久删除选中的 ${selectedIds.length} 个文件及其标签关联，删除后无法恢复`"
      icon="mdi-delete-sweep-outline"
      confirm-text="确认删除"
      :loading="deletingBatch"
      @confirm="deleteBatch"
    ></ConfirmDialog>

    <ConfirmDialog
      v-model="showFolderDelete"
      title="删除文件夹"
      subtitle="文件夹及其中的所有子文件夹和文件将被永久删除，无法恢复"
      icon="mdi-folder-delete-outline"
      confirm-text="确认删除"
      :loading="deletingFolder"
      @confirm="deleteFolder"
    >
      <v-sheet class="target-box" color="surface-light">
        <v-avatar color="amber-lighten-5" size="34" rounded="lg" variant="flat">
          <v-icon size="20" color="#F9A825" icon="mdi-folder"></v-icon>
        </v-avatar>
        <span class="target-box__text">
          {{ folderDeleteTarget.name }}<template v-if="folderDeleteTarget.folderCount">（含 {{ folderDeleteTarget.folderCount }} 个子文件夹）</template>
        </span>
      </v-sheet>
    </ConfirmDialog>

    <ConfirmDialog
      v-model="showTagDelete"
      title="删除标签"
      :subtitle="`删除标签「${tagDeleteTarget.name || ''}」后，所有文件和文件夹上的该标签将一并移除，内容本身不受影响`"
      icon="mdi-tag-remove-outline"
      confirm-text="确认删除"
      :loading="deletingTag"
      @confirm="deleteTag"
    ></ConfirmDialog>

    <!-- 分享设置 -->
    <AppDialog
      v-model="showShareDialog"
      content-class="fm-dialog"
      title="分享这份文件"
      :subtitle="shareTargetPrivate ? '仅拿到链接和访问密码的人可以查看' : '分享后任何拿到链接的人都可以下载'"
      icon="mdi-share-variant-outline"
      max-width="480"
    >
      <v-sheet class="target-box mb-4" color="surface-light">
        <v-avatar :style="fileIconStyle(shareItem.uploadFilename)" size="34" rounded="lg" variant="flat">
          <v-icon size="18" :icon="fileMeta(shareItem.uploadFilename).icon"></v-icon>
        </v-avatar>
        <span class="target-box__text">{{ shareItem.uploadFilename }}</span>
      </v-sheet>

      <v-alert
        v-if="shareTargetPrivate"
        type="info"
        variant="tonal"
        density="compact"
        icon="mdi-lock-outline"
        class="mb-3 text-caption"
      >
        该文件带有私有标签，分享必须设置访问密码，仅拿到链接和密码的人可以查看
      </v-alert>
      <v-switch
        v-model="shareItem.haveUserSeeKey"
        :disabled="shareTargetPrivate"
        :label="shareTargetPrivate ? '启用访问密码（私有内容必须开启）' : '启用访问密码'"
        color="primary"
      ></v-switch>

      <v-text-field
        v-show="shareItem.haveUserSeeKey"
        v-model="shareItem.userSeeKey"
        class="mt-2"
        label="访问密码"
        prepend-inner-icon="mdi-key-variant"
        clearable
      ></v-text-field>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showShareDialog = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="sharing" @click="submitShare">立即分享</v-btn>
      </template>
    </AppDialog>

    <!-- 分享结果 -->
    <AppDialog v-model="showSuccessDialog" title="分享成功" subtitle="复制下面的内容，发送给需要的人" icon="mdi-check-circle-outline" tone="success" max-width="480">
      <div class="share-link">{{ successShareInfo }}</div>
      <v-btn class="mt-3" block variant="tonal" color="primary" prepend-icon="mdi-content-copy" @click="copy">
        复制链接与密码
      </v-btn>
    </AppDialog>

    <!-- 共享状态 -->
    <AppDialog v-model="showStatusDialog" title="共享状态" subtitle="任何拿到链接的人都可以下载这个文件" icon="mdi-share-variant-outline" tone="purple" max-width="960">
      <div class="share-link">{{ successShareInfo }}</div>

      <div class="d-flex justify-center mt-3">
        <v-btn variant="tonal" color="primary" size="small" prepend-icon="mdi-content-copy" @click="copy">
          复制链接
        </v-btn>
      </div>

      <v-divider class="my-4"></v-divider>

      <ViewLogTable v-if="showStatusDialog" :target="statusItem.id" :types="1"></ViewLogTable>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showStatusDialog = false">关闭</v-btn>
        <v-btn
          v-if="showShareBtn"
          color="error"
          variant="flat"
          :loading="cancelling"
          @click="cancelShare"
        >
          取消分享
        </v-btn>
      </template>
    </AppDialog>

    <!-- 右键上下文菜单 -->
    <ContextMenu
      v-model="ctxShow"
      :position="ctxPos"
      :items="ctxItems"
      @select="onCtxSelect"
    ></ContextMenu>

    <v-snackbar v-model="snackbar" :color="color">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import EmptyState from '@/components/ui/empty-state.vue'
import AppDialog from '@/components/ui/app-dialog.vue'
import ConfirmDialog from '@/components/ui/confirm-dialog.vue'
import ViewLogTable from '@/components/view-log-list.vue'
import FileActionsMenu from '@/components/file-manager/file-actions-menu.vue'
import MoveDialog from '@/components/file-manager/move-dialog.vue'
import TagAssignDialog from '@/components/file-manager/tag-assign-dialog.vue'
import ContextMenu from '@/components/file-manager/context-menu.vue'
import {
  formatSize,
  formatDateTime,
  formatShortDateTime,
  fileMeta,
  fileIconStyle,
  middleEllipsis
} from '@/utils/format'
import { copyText } from '@/utils/clipboard'

const TAG_PALETTE = ['#1976D2', '#2E7D32', '#EF6C00', '#D32F2F', '#673AB7', '#00897B', '#D81B60', '#546E7A']
const FOLDER_NAME_COLLATOR = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })

export default {
  name: 'FileListView',
  components: {
    EmptyState,
    AppDialog,
    ConfirmDialog,
    ViewLogTable,
    FileActionsMenu,
    MoveDialog,
    TagAssignDialog,
    ContextMenu
  },
  data: () => ({
    // 目录与筛选状态
    folderId: 0,
    breadcrumb: [{ id: 0, name: '全部文件' }],
    folders: [],
    folderTree: [],
    // 侧边栏文件夹目录树（来源 /folder/tree，仅文件夹）
    sidebarFolders: [],
    sidebarFoldersLoading: false,
    expandedFolderIds: [],
    tags: [],
    keyword: '',
    activeKeyword: '',
    tagFilter: [],
    quickFilter: '',
    typeFilter: '',
    sortKey: 'createTime',
    sortOrder: 'desc',
    sortValue: 'createTime_desc',
    viewMode: 'list',
    typeOptions: [
      { title: '全部类型', value: '' },
      { title: '图片', value: 'image' },
      { title: '视频', value: 'video' },
      { title: '音频', value: 'audio' },
      { title: '文档', value: 'doc' },
      { title: '压缩包', value: 'archive' },
      { title: '安装包', value: 'app' },
      { title: '其他', value: 'other' }
    ],
    sortOptions: [
      { title: '最新上传', value: 'createTime_desc' },
      { title: '最早上传', value: 'createTime_asc' },
      { title: '文件名 A→Z', value: 'name_asc' },
      { title: '文件名 Z→A', value: 'name_desc' },
      { title: '文件最大优先', value: 'size_desc' },
      { title: '文件最小优先', value: 'size_asc' }
    ],
    // 文件列表分页
    files: [],
    page: 1,
    size: 30,
    total: 0,
    pageCount: 0,
    selectedIds: [],
    loading: true,
    uploading: false,
    searchTimer: null,
    fileReqSeq: 0,
    // 右键菜单
    ctxShow: false,
    ctxPos: [0, 0],
    ctxKind: 'blank',
    ctxItem: {},
    // 拖拽上传 / 拖拽移动
    dragDepth: 0,
    dragActive: false,
    dragIds: [],
    dropFolderId: 0,
    // 磁盘信息
    useSize: '',
    availableDisk: '',
    usedBytes: 0,
    availableBytes: 0,
    // 文件夹弹窗
    showFolderDialog: false,
    folderDialogMode: 'create',
    folderIdTarget: 0,
    folderName: '',
    folderError: '',
    folderSaving: false,
    showFolderDelete: false,
    folderDeleteTarget: {},
    deletingFolder: false,
    // 移动弹窗
    showMoveDialog: false,
    moveContext: { type: '', id: 0, ids: [] },
    moveDisabledIds: [],
    moveInitialFolderId: 0,
    moveTargetName: '',
    moveTargetIcon: 'mdi-file-outline',
    moveTitle: '移动到',
    moving: false,
    // 标签弹窗
    showTagAssign: false,
    tagAssignFileIds: [],
    tagAssignFolderIds: [],
    tagAssignMode: 'replace',
    tagAssignInitial: [],
    tagAssignLabel: '',
    tagAssignIcon: 'mdi-file-outline',
    tagAssignTitle: '设置标签',
    tagAssignSubtitle: '',
    tagging: false,
    showTagForm: false,
    tagForm: { id: 0, name: '', color: TAG_PALETTE[0], private: false },
    tagPalette: TAG_PALETTE,
    tagError: '',
    tagSaving: false,
    showTagDelete: false,
    tagDeleteTarget: {},
    deletingTag: false,
    // 批量删除
    showBatchDelete: false,
    deletingBatch: false,
    // 文件重命名 / 删除
    showRename: false,
    renameTarget: {},
    newName: '',
    renameError: '',
    renaming: false,
    showDeleteDialog: false,
    deleteTarget: {},
    deleteSubtitle: '',
    deleting: false,
    // 分享相关（沿用原有实现）
    loggedIn: false,
    // 当前访问 IP 是否在白名单内（由 /login/check 返回）
    ipWhitelisted: false,
    showShareBtn: false,
    showShareDialog: false,
    shareItem: {},
    sharing: false,
    showSuccessDialog: false,
    successShareInfo: '',
    showStatusDialog: false,
    statusItem: {},
    cancelling: false,
    snackbar: false,
    message: '',
    color: 'success'
  }),
  computed: {
    // 已登录或白名单 IP 才允许上传 / 新建文件夹等写操作（与后端 SecurityInterceptor 口径一致）
    canUpload () {
      return this.loggedIn || this.ipWhitelisted
    },
    // 分享目标是否带私有标签（含文件夹继承）：私有内容分享必须设置访问密码
    shareTargetPrivate () {
      return Array.isArray(this.shareItem.tags) && this.shareItem.tags.some((t) => t && t.private)
    },
    // 按 parentId 分组的文件夹索引，组内按名称自然排序（类似资源管理器）
    sidebarFolderMap () {
      const map = new Map()
      const list = Array.isArray(this.sidebarFolders) ? this.sidebarFolders : []
      list.forEach((f) => {
        if (!f || f.id == null) {
          return
        }
        const parentId = Number(f.parentId) || 0
        if (!map.has(parentId)) {
          map.set(parentId, [])
        }
        map.get(parentId).push(f)
      })
      map.forEach((items) => {
        items.sort((a, b) => FOLDER_NAME_COLLATOR.compare(a.name || '', b.name || '') || Number(a.id) - Number(b.id))
      })
      return map
    },
    // 当前展开状态下可见的目录树行（只含文件夹，不含文件）
    sidebarRows () {
      const map = this.sidebarFolderMap
      const expanded = new Set(this.expandedFolderIds.map((v) => Number(v)))
      const activeId = this.isGlobalScope ? null : Number(this.folderId)
      const visited = new Set()
      const rows = []
      const walk = (parentId, depth) => {
        if (depth > 32) {
          return
        }
        const children = map.get(parentId) || []
        children.forEach((f) => {
          const id = Number(f.id)
          if (!id || visited.has(id)) {
            return
          }
          visited.add(id)
          const hasChildren = (map.get(id) || []).length > 0
          const isExpanded = hasChildren && expanded.has(id)
          rows.push({
            id,
            name: f.name || '',
            path: f.path || f.name || '',
            depth,
            hasChildren,
            isExpanded,
            isActive: activeId != null && activeId === id
          })
          if (isExpanded) {
            walk(id, depth + 1)
          }
        })
      }
      walk(0, 0)
      return rows
    },
    isGlobalScope () {
      return !!(this.activeKeyword || this.tagFilter.length > 0 || this.quickFilter)
    },
    hasActiveFilter () {
      return !!(this.activeKeyword || this.tagFilter.length > 0 || this.quickFilter || this.typeFilter || this.keyword)
    },
    showFolders () {
      return !this.isGlobalScope && !this.typeFilter
    },
    foldersEmptyForView () {
      return !this.showFolders || this.folders.length === 0
    },
    isRootView () {
      return this.folderId === 0 && !this.hasActiveFilter
    },
    globalScopeLabel () {
      if (this.activeKeyword) {
        return `搜索“${this.activeKeyword}”${this.tagFilter.length ? ' · 标签筛选' : ''}`
      }
      if (this.quickFilter === 'shared') {
        return '已共享文件'
      }
      if (this.quickFilter === 'untagged') {
        return '未标签文件'
      }
      if (this.tagFilter.length) {
        return `标签筛选（${this.tagFilter.length} 个标签）`
      }
      return ''
    },
    allSelected () {
      return this.files.length > 0 && this.files.every((f) => this.selectedIds.includes(f.id))
    },
    someSelected () {
      return this.selectedIds.length > 0 && !this.allSelected
    },
    storagePercent () {
      const total = this.usedBytes + this.availableBytes
      if (total <= 0) {
        return 0
      }
      return Math.min(100, Math.round((this.usedBytes / total) * 100))
    },
    activeFilterChips () {
      const chips = []
      if (this.activeKeyword) {
        chips.push({ key: 'keyword', label: `关键词：${this.activeKeyword}`, color: 'primary' })
      }
      if (this.quickFilter === 'shared') {
        chips.push({ key: 'quick', label: '仅已共享', color: 'purple' })
      }
      if (this.quickFilter === 'untagged') {
        chips.push({ key: 'quick', label: '未标签', color: 'secondary' })
      }
      this.tagFilter.forEach((id) => {
        const tag = this.tags.find((t) => t.id === id)
        chips.push({ key: `tag:${id}`, label: `标签：${tag ? tag.name : `#${id}`}`, color: 'primary' })
      })
      if (this.typeFilter) {
        const opt = this.typeOptions.find((o) => o.value === this.typeFilter)
        chips.push({ key: 'type', label: `类型：${opt ? opt.title : this.typeFilter}`, color: 'info' })
      }
      return chips
    },
    emptyIcon () {
      if (this.activeKeyword) {
        return 'mdi-file-search-outline'
      }
      if (this.isGlobalScope) {
        return 'mdi-folder-search-outline'
      }
      if (this.hasActiveFilter) {
        return 'mdi-filter-off-outline'
      }
      if (this.folderId === 0) {
        return 'mdi-folder-open-outline'
      }
      return 'mdi-folder-outline'
    },
    emptyTitle () {
      if (this.activeKeyword) {
        return '没有找到匹配的文件'
      }
      if (this.quickFilter === 'shared') {
        return '还没有共享的文件'
      }
      if (this.quickFilter === 'untagged') {
        return '所有文件都已添加标签'
      }
      if (this.tagFilter.length > 1) {
        return '没有同时包含所选标签的文件'
      }
      if (this.tagFilter.length === 1) {
        return '该标签下还没有文件'
      }
      if (this.typeFilter) {
        return '当前类型下没有文件'
      }
      if (this.folderId === 0) {
        return this.canUpload ? '还没有上传过文件' : '暂无可查看的文件'
      }
      return '这个文件夹是空的'
    },
    emptySubtitle () {
      if (this.activeKeyword) {
        return '换个关键词试试，支持同时搜索文件名和标签名'
      }
      if (this.isGlobalScope || this.hasActiveFilter) {
        return '可以清除筛选条件查看全部文件'
      }
      if (!this.canUpload) {
        return '当前为访客浏览模式，登录后即可上传、整理和分享文件'
      }
      return '点击右上角上传文件，或新建文件夹来整理你的文件'
    },
    currentFolderName () {
      const last = this.breadcrumb[this.breadcrumb.length - 1]
      return (last && last.name) || '全部文件'
    },
    ctxItems () {
      const item = this.ctxItem || {}
      if (this.ctxKind === 'file') {
        const multi = this.selectedIds.length > 1 && this.selectedIds.includes(item.id)
        if (multi) {
          const multiItems = [
            { key: 'batchMove', title: `移动 ${this.selectedIds.length} 项到…`, icon: 'mdi-folder-move-outline' }
          ]
          if (this.loggedIn) {
            multiItems.push({ key: 'batchTags', title: `为 ${this.selectedIds.length} 项加标签`, icon: 'mdi-tag-plus-outline' })
          }
          multiItems.push(
            { key: 'batchDownload', title: `下载 ${this.selectedIds.length} 项`, icon: 'mdi-download-outline' },
            { divider: true },
            { key: 'clearSelection', title: '取消选择', icon: 'mdi-checkbox-blank-outline' },
            { key: 'batchDelete', title: `删除 ${this.selectedIds.length} 项`, icon: 'mdi-delete-outline', color: 'error' }
          )
          return multiItems
        }
        const items = [
          { key: 'preview', title: '预览 / 打开', icon: 'mdi-eye-outline' },
          { key: 'download', title: '下载', icon: 'mdi-download-outline' }
        ]
        if (this.showShareBtn && !item.publicUser) {
          items.push({ key: 'share', title: '分享', icon: 'mdi-share-variant-outline', color: 'purple' })
        }
        if (item.publicUser) {
          items.push({ key: 'status', title: '共享状态', icon: 'mdi-share-variant-outline', color: 'purple' })
          items.push({ key: 'copyLink', title: '复制分享链接', icon: 'mdi-link-variant' })
        }
        items.push(
          { divider: true },
          { key: 'rename', title: '重命名', icon: 'mdi-pencil-outline' },
          { key: 'move', title: '移动到…', icon: 'mdi-folder-move-outline' }
        )
        if (this.loggedIn) {
          items.push({ key: 'tags', title: '设置标签', icon: 'mdi-tag-multiple-outline' })
        }
        if (this.isGlobalScope) {
          items.push({ key: 'locate', title: '打开所在文件夹', icon: 'mdi-folder-open-outline' })
        }
        items.push(
          { divider: true },
          { key: 'delete', title: '删除', icon: 'mdi-delete-outline', color: 'error' }
        )
        return items
      }
      if (this.ctxKind === 'folder') {
        const items = [
          { key: 'open', title: '打开', icon: 'mdi-folder-open-outline' },
          { key: 'rename', title: '重命名', icon: 'mdi-pencil-outline' },
          { key: 'move', title: '移动到…', icon: 'mdi-folder-move-outline' }
        ]
        if (this.loggedIn) {
          items.push({ key: 'tags', title: '设置标签', icon: 'mdi-tag-multiple-outline' })
        }
        items.push(
          { divider: true },
          { key: 'delete', title: '删除文件夹', icon: 'mdi-delete-outline', color: 'error' }
        )
        return items
      }
      // 空白区域
      const items = []
      if (this.canUpload) {
        items.push(
          { key: 'newFolder', title: '新建文件夹', icon: 'mdi-folder-plus-outline' },
          { key: 'upload', title: '上传文件', icon: 'mdi-cloud-upload-outline' }
        )
      }
      items.push({ key: 'refresh', title: '刷新', icon: 'mdi-refresh' })
      if (this.files.length) {
        items.push(
          { divider: true },
          { key: 'selectAll', title: '全选本页文件', icon: 'mdi-checkbox-multiple-marked-outline' }
        )
      }
      items.push(
        { divider: true },
        {
          key: 'toggleView',
          title: this.viewMode === 'list' ? '切换到网格视图' : '切换到列表视图',
          icon: this.viewMode === 'list' ? 'mdi-view-grid-outline' : 'mdi-view-list-outline'
        }
      )
      return items
    }
  },
  watch: {
    folderId () {
      // 切换到深层文件夹时自动展开其上级，让当前项在树中可见
      this.expandSidebarAncestors(this.folderId)
    },
    sidebarFolders () {
      this.expandSidebarAncestors(this.folderId)
    }
  },
  created () {
    this.restoreSidebarExpanded()
    const qf = parseInt(this.$route.query.folderId, 10)
    if (!Number.isNaN(qf) && qf > 0) {
      this.folderId = qf
    }
    try {
      const savedView = window.localStorage.getItem('share_file_view_mode')
      if (savedView === 'list' || savedView === 'grid') {
        this.viewMode = savedView
      }
    } catch (e) {
      // 忽略存储不可用
    }
    this.checkLogin()
    this.getDiskMessage()
    this.loadTags()
    this.loadFolders()
    this.loadSidebarFolders()
    this.getFiles()
  },
  mounted () {
    window.addEventListener('keydown', this.onGlobalKeydown)
  },
  beforeUnmount () {
    if (this.searchTimer) {
      window.clearTimeout(this.searchTimer)
    }
    window.removeEventListener('keydown', this.onGlobalKeydown)
  },
  methods: {
    formatSize,
    formatDateTime,
    formatShortDateTime,
    fileMeta,
    fileIconStyle,
    middleEllipsis,
    hexToRgba (hex, alpha) {
      const value = String(hex || '#1976D2').replace('#', '')
      const full = value.length === 3 ? value.split('').map((c) => c + c).join('') : value
      const num = parseInt(full, 16)
      if (Number.isNaN(num)) {
        return `rgba(25, 118, 210, ${alpha})`
      }
      const r = (num >> 16) & 255
      const g = (num >> 8) & 255
      const b = num & 255
      return `rgba(${r}, ${g}, ${b}, ${alpha})`
    },
    tagChipStyle (tag) {
      const color = tag.color || '#1976D2'
      return { background: this.hexToRgba(color, 0.12), color }
    },
    // 文件夹是否私有：自身或继承标签中含私有标签（后端已保证私有文件夹对他人整体不可见）
    folderIsPrivate (folder) {
      return Array.isArray(folder.tags) && folder.tags.some((t) => t && t.private)
    },
    inlineUrl (item) {
      return `${item.path}?filename=${encodeURIComponent(item.uploadFilename || '')}&type=inline`
    },
    attachmentUrl (item) {
      return `${item.path}?filename=${encodeURIComponent(item.uploadFilename || '')}&type=attachment`
    },

    /* -------------------- 数据加载 -------------------- */
    toast (message, color = 'success') {
      this.message = message
      this.color = color
      this.snackbar = true
    },
    bytes (value) {
      const mb = Number(value || 0) / 1024 / 1024
      return mb < 1024 ? `${mb.toFixed(2)} MB` : `${(mb / 1024).toFixed(2)} GB`
    },
    getDiskMessage () {
      this.httpGet('/upload/disk', (json) => {
        if (json.status !== 200 || !json.data) {
          return
        }
        this.usedBytes = Number(json.data.userDisk || 0)
        this.availableBytes = Number(json.data.availableDisk || 0)
        this.useSize = this.bytes(json.data.userDisk)
        this.availableDisk = this.bytes(json.data.availableDisk)
      })
    },
    loadTags () {
      this.httpGet('/file/tags', (json) => {
        if (json.status === 200 && Array.isArray(json.data)) {
          this.tags = json.data
        }
      })
    },
    loadFolders () {
      this.httpGet(`/folder/list?parentId=${this.folderId}`, (json) => {
        if (json.status !== 200) {
          if (this.folderId !== 0) {
            this.folderId = 0
            this.breadcrumb = [{ id: 0, name: '全部文件' }]
            this.syncRoute()
            this.loadFolders()
            this.getFiles()
            return
          }
          this.folders = []
          this.toast(json.message || '文件夹加载失败', 'error')
          return
        }
        const data = json.data || {}
        this.folders = data.folders || []
        this.breadcrumb = data.breadcrumb && data.breadcrumb.length
          ? data.breadcrumb
          : [{ id: 0, name: '全部文件' }]
      })
    },
    /* -------------------- 侧边栏文件夹目录树 -------------------- */
    loadSidebarFolders () {
      this.sidebarFoldersLoading = true
      this.httpGet('/folder/tree', (json) => {
        this.sidebarFoldersLoading = false
        if (!json || json.status !== 200) {
          // 目录树加载失败时静默降级，不打断主列表使用
          return
        }
        const list = Array.isArray(json.data) ? json.data : []
        this.sidebarFolders = list.filter((f) => f && Number(f.id) > 0)
      })
    },
    restoreSidebarExpanded () {
      try {
        const raw = window.localStorage.getItem('share_file_sidebar_expanded')
        const arr = JSON.parse(raw || '[]')
        if (Array.isArray(arr)) {
          this.expandedFolderIds = arr.map((v) => Number(v)).filter((v) => Number.isFinite(v) && v > 0)
        }
      } catch (e) {
        // 忽略存储不可用或内容损坏
      }
    },
    persistSidebarExpanded () {
      try {
        window.localStorage.setItem('share_file_sidebar_expanded', JSON.stringify(this.expandedFolderIds))
      } catch (e) {
        // 忽略存储不可用
      }
    },
    setFolderExpanded (id, expanded) {
      const folderId = Number(id)
      if (!folderId) {
        return
      }
      const idx = this.expandedFolderIds.indexOf(folderId)
      if (expanded && idx < 0) {
        this.expandedFolderIds.push(folderId)
        this.persistSidebarExpanded()
      } else if (!expanded && idx >= 0) {
        this.expandedFolderIds.splice(idx, 1)
        this.persistSidebarExpanded()
      }
    },
    toggleSidebarFolder (id) {
      const folderId = Number(id)
      if (!folderId) {
        return
      }
      const idx = this.expandedFolderIds.indexOf(folderId)
      if (idx >= 0) {
        this.expandedFolderIds.splice(idx, 1)
      } else {
        this.expandedFolderIds.push(folderId)
      }
      this.persistSidebarExpanded()
    },
    // 展开指定文件夹的所有上级目录，保证它在树中可见（不含自身）
    expandSidebarAncestors (id) {
      const target = Number(id)
      if (!target || !this.sidebarFolders.length) {
        return
      }
      const parentMap = new Map()
      this.sidebarFolders.forEach((f) => parentMap.set(Number(f.id), Number(f.parentId) || 0))
      if (!parentMap.has(target)) {
        return
      }
      const ancestors = []
      let cur = parentMap.get(target) || 0
      let guard = 0
      const seen = new Set()
      while (cur && guard < 64 && !seen.has(cur)) {
        seen.add(cur)
        ancestors.push(cur)
        cur = parentMap.get(cur) || 0
        guard += 1
      }
      let changed = false
      ancestors.forEach((pid) => {
        if (!this.expandedFolderIds.includes(pid)) {
          this.expandedFolderIds.push(pid)
          changed = true
        }
      })
      if (changed) {
        this.persistSidebarExpanded()
      }
    },
    openSidebarFolder (row) {
      if (!row || !row.id) {
        return
      }
      this.openFolder(row.id)
    },
    onTreeExpandKey (row) {
      if (row && row.hasChildren && !row.isExpanded) {
        this.setFolderExpanded(row.id, true)
      }
    },
    onTreeCollapseKey (row) {
      if (row && row.hasChildren && row.isExpanded) {
        this.setFolderExpanded(row.id, false)
      }
    },
    getFiles () {
      const kw = (this.activeKeyword || '').trim()
      const globalScope = !!kw || this.tagFilter.length > 0 || !!this.quickFilter
      const params = new URLSearchParams()
      params.set('page', String(this.page))
      params.set('size', String(this.size))
      if (kw) {
        params.set('key', kw)
      }
      if (!globalScope) {
        params.set('folderId', String(this.folderId))
      }
      if (this.tagFilter.length) {
        params.set('tagIds', this.tagFilter.join(','))
      }
      if (this.quickFilter === 'shared') {
        params.set('shared', 'true')
      } else if (this.quickFilter === 'untagged') {
        params.set('untagged', 'true')
      }
      if (this.typeFilter) {
        params.set('type', this.typeFilter)
      }
      params.set('sort', this.sortKey)
      params.set('order', this.sortOrder)

      this.loading = true
      const seq = ++this.fileReqSeq
      this.httpGet(`/file/list?${params.toString()}`, (json) => {
        // 快速切换目录 / 输入搜索词时，丢弃过期响应，避免旧数据覆盖新数据
        if (seq !== this.fileReqSeq) {
          return
        }
        this.loading = false
        if (json.status !== 200) {
          this.files = []
          this.total = 0
          this.pageCount = 0
          this.selectedIds = []
          this.toast(json.message || '文件列表加载失败', 'error')
          return
        }
        const page = json.page || {}
        this.files = page.content || []
        this.total = (page.page && page.page.totalElements) || 0
        this.pageCount = (page.page && page.page.totalPages) || 0
        this.selectedIds = []
        // 删除 / 移动后当前页可能超出总页数，回退到最后一页
        if (this.page > 1 && this.pageCount > 0 && this.page > this.pageCount) {
          this.page = this.pageCount
          this.getFiles()
        }
      })
    },
    refresh () {
      this.getDiskMessage()
      this.loadTags()
      this.loadFolders()
      this.loadSidebarFolders()
      this.getFiles()
    },

    /* -------------------- 目录导航与筛选 -------------------- */
    syncRoute () {
      const query = this.folderId > 0 ? { folderId: String(this.folderId) } : {}
      const current = this.$route.query || {}
      const same = (current.folderId || '') === (query.folderId || '')
      if (!same) {
        this.$router.replace({ path: '/file', query }).catch(() => {})
      }
    },
    scrollTop () {
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },
    openFolder (id) {
      const target = Number(id) || 0
      this.folderId = target
      this.page = 1
      this.keyword = ''
      this.activeKeyword = ''
      this.tagFilter = []
      this.quickFilter = ''
      this.typeFilter = ''
      this.selectedIds = []
      this.folders = []
      this.files = []
      this.syncRoute()
      this.loadFolders()
      this.getFiles()
      this.scrollTop()
    },
    goRoot () {
      this.openFolder(0)
    },
    onKeywordInput (val) {
      this.keyword = val == null ? '' : String(val)
      if (this.searchTimer) {
        window.clearTimeout(this.searchTimer)
      }
      this.searchTimer = window.setTimeout(() => {
        const kw = (this.keyword || '').trim()
        if (kw === this.activeKeyword) {
          return
        }
        this.activeKeyword = kw
        this.page = 1
        if (!this.isGlobalScope) {
          this.loadFolders()
        }
        this.getFiles()
      }, 320)
    },
    toggleTagFilter (id) {
      if (this.quickFilter === 'untagged') {
        this.quickFilter = ''
      }
      const idx = this.tagFilter.indexOf(id)
      if (idx >= 0) {
        this.tagFilter.splice(idx, 1)
      } else {
        this.tagFilter.push(id)
      }
      this.page = 1
      this.getFiles()
    },
    toggleQuick (name) {
      this.keyword = ''
      this.activeKeyword = ''
      this.typeFilter = ''
      this.tagFilter = []
      this.quickFilter = this.quickFilter === name ? '' : name
      this.page = 1
      if (!this.isGlobalScope) {
        this.loadFolders()
      }
      this.getFiles()
    },
    onFilterChange () {
      this.page = 1
      this.getFiles()
    },
    onSortChange (val) {
      const idx = String(val).lastIndexOf('_')
      this.sortKey = idx >= 0 ? String(val).slice(0, idx) : 'createTime'
      this.sortOrder = idx >= 0 ? String(val).slice(idx + 1) : 'desc'
      this.page = 1
      this.getFiles()
    },
    onViewModeChange (val) {
      try {
        window.localStorage.setItem('share_file_view_mode', val)
      } catch (e) {
        // 忽略存储不可用
      }
    },
    clearFilters () {
      this.keyword = ''
      this.activeKeyword = ''
      this.tagFilter = []
      this.quickFilter = ''
      this.typeFilter = ''
      this.page = 1
      this.loadFolders()
      this.getFiles()
    },
    removeActiveFilter (key) {
      if (key === 'keyword') {
        this.keyword = ''
        this.activeKeyword = ''
      } else if (key === 'quick') {
        this.quickFilter = ''
      } else if (key === 'type') {
        this.typeFilter = ''
      } else if (String(key).startsWith('tag:')) {
        const id = Number(String(key).slice(4))
        this.tagFilter = this.tagFilter.filter((tid) => tid !== id)
      }
      this.page = 1
      if (!this.isGlobalScope) {
        this.loadFolders()
      }
      this.getFiles()
    },
    pageChange (page) {
      this.page = page
      this.getFiles()
      this.scrollTop()
    },

    /* -------------------- 选择与上传 -------------------- */
    toggleSelect (id) {
      const idx = this.selectedIds.indexOf(id)
      if (idx >= 0) {
        this.selectedIds.splice(idx, 1)
      } else {
        this.selectedIds.push(id)
      }
    },
    toggleSelectAll () {
      if (this.allSelected) {
        this.selectedIds = []
      } else {
        this.selectedIds = this.files.map((f) => f.id)
      }
    },
    clearSelection () {
      this.selectedIds = []
    },
    chooseFiles () {
      if (!this.canUpload) {
        this.toast('请先登录后再上传文件', 'warning')
        return
      }
      if (this.uploading) {
        return
      }
      const input = this.$refs.fileInput
      if (input) {
        input.click()
      }
    },
    onFilesPicked (event) {
      const files = Array.from(event.target.files || [])
      event.target.value = ''
      if (!files.length) {
        return
      }
      this.uploadFiles(files)
    },
    uploadFiles (fileList, folderId = this.folderId) {
      if (!this.canUpload) {
        this.toast('请先登录后再上传文件', 'warning')
        return
      }
      const form = new FormData()
      fileList.forEach((file) => form.append('files', file))
      form.append('folderId', String(folderId))
      this.uploading = true
      this.$http.upload('/upload', form, (json) => {
        this.uploading = false
        if (json && json.code === 0 && json.data) {
          const succ = json.data.succMap || {}
          const err = json.data.errFiles || []
          const succCount = Object.keys(succ).length
          if (succCount > 0) {
            this.toast(err.length ? `成功上传 ${succCount} 个文件，${err.length} 个失败` : `成功上传 ${succCount} 个文件`, err.length ? 'warning' : 'success')
          } else {
            this.toast(err.length ? `上传失败：${err[0]}` : '上传失败', 'error')
          }
          if (succCount > 0) {
            this.refresh()
          }
        } else {
          this.toast((json && json.msg) || (json && json.message) || '上传失败', 'error')
        }
      }, { timeout: 0 })
    },

    /* -------------------- 文件夹管理 -------------------- */
    openFolderCreate () {
      if (!this.canUpload) {
        this.toast('请先登录后再新建文件夹', 'warning')
        return
      }
      this.folderDialogMode = 'create'
      this.folderIdTarget = 0
      this.folderName = ''
      this.folderError = ''
      this.showFolderDialog = true
    },
    openFolderRename (folder) {
      this.folderDialogMode = 'rename'
      this.folderIdTarget = folder.id
      this.folderName = folder.name
      this.folderError = ''
      this.showFolderDialog = true
    },
    submitFolderDialog () {
      const name = (this.folderName || '').trim()
      if (!name) {
        this.folderError = '文件夹名称不能为空'
        return
      }
      if (name === '.' || name === '..') {
        this.folderError = '文件夹名称不合法'
        return
      }
      if (/[\\/:*?"<>|]/.test(name)) {
        this.folderError = '文件夹名称不能包含 \\ / : * ? " < > |'
        return
      }
      if (this.folderSaving) {
        return
      }
      this.folderError = ''
      this.folderSaving = true
      if (this.folderDialogMode === 'create') {
        this.httpPost('/folder/create', { name, parentId: this.folderId }, (json) => {
          this.handleFolderSubmit(json, '文件夹创建成功')
        })
      } else {
        this.httpPost('/folder/rename', { id: this.folderIdTarget, name }, (json) => {
          this.handleFolderSubmit(json, '文件夹已重命名')
        })
      }
    },
    handleFolderSubmit (json, okMsg) {
      this.folderSaving = false
      if (json.status === 200) {
        this.showFolderDialog = false
        this.toast(okMsg)
        this.loadFolders()
        if (this.folderDialogMode === 'create' && this.folderId > 0) {
          // 在深层目录新建时展开父文件夹，方便在侧栏看到新文件夹
          this.setFolderExpanded(this.folderId, true)
        }
        this.loadSidebarFolders()
      } else {
        this.folderError = json.message || '操作失败，请稍后重试'
      }
    },
    openFolderDelete (folder) {
      this.folderDeleteTarget = folder
      this.showFolderDelete = true
    },
    deleteFolder () {
      if (this.deletingFolder) {
        return
      }
      this.deletingFolder = true
      this.$http.delete('/folder/delete', { id: this.folderDeleteTarget.id }, (json) => {
        this.deletingFolder = false
        this.showFolderDelete = false
        if (json.status === 200) {
          const d = json.data || {}
          this.toast(`已删除 ${d.deletedFolders || 1} 个文件夹、${d.deletedFiles || 0} 个文件`)
          this.refresh()
        } else {
          this.toast(json.message || '删除失败，请稍后重试', 'error')
        }
      })
    },

    /* -------------------- 移动（文件 / 批量 / 文件夹） -------------------- */
    prepareMove (callback) {
      this.httpGet('/folder/tree', (json) => {
        if (json.status !== 200) {
          this.toast(json.message || '文件夹列表加载失败', 'error')
          return
        }
        this.folderTree = Array.isArray(json.data) ? json.data : []
        callback()
      })
    },
    collectDescendants (folderId) {
      const parentMap = new Map()
      this.folderTree.forEach((f) => parentMap.set(f.id, f.parentId))
      const result = []
      this.folderTree.forEach((f) => {
        let cur = f.parentId
        let guard = 0
        while (cur && guard < 64) {
          if (cur === folderId) {
            result.push(f.id)
            break
          }
          cur = parentMap.get(cur) || 0
          guard += 1
        }
      })
      return result
    },
    openFileMove (item) {
      this.prepareMove(() => {
        this.moveContext = { type: 'files', id: 0, ids: [item.id] }
        this.moveDisabledIds = []
        this.moveInitialFolderId = item.folderId || 0
        this.moveTargetName = item.uploadFilename
        this.moveTargetIcon = fileMeta(item.uploadFilename).icon
        this.moveTitle = '移动文件'
        this.showMoveDialog = true
      })
    },
    openBatchMove () {
      if (!this.selectedIds.length) {
        return
      }
      const ids = [...this.selectedIds]
      this.prepareMove(() => {
        this.moveContext = { type: 'batch', id: 0, ids }
        this.moveDisabledIds = []
        this.moveInitialFolderId = this.isGlobalScope ? 0 : this.folderId
        this.moveTargetName = `已选择的 ${ids.length} 个文件`
        this.moveTargetIcon = 'mdi-file-multiple-outline'
        this.moveTitle = '批量移动文件'
        this.showMoveDialog = true
      })
    },
    openFolderMove (folder) {
      this.prepareMove(() => {
        this.moveContext = { type: 'folder', id: folder.id, ids: [] }
        this.moveDisabledIds = [folder.id, ...this.collectDescendants(folder.id)]
        this.moveInitialFolderId = folder.parentId || 0
        this.moveTargetName = folder.name
        this.moveTargetIcon = 'mdi-folder-outline'
        this.moveTitle = '移动文件夹'
        this.showMoveDialog = true
      })
    },
    confirmMove (targetFolderId) {
      if (this.moving) {
        return
      }
      const ctx = this.moveContext
      let url = ''
      let payload = {}
      let okMsg = ''
      if (ctx.type === 'folder') {
        url = '/folder/move'
        payload = { id: ctx.id, parentId: targetFolderId }
        okMsg = '文件夹已移动'
      } else {
        url = '/file/batch/move'
        payload = { ids: ctx.ids, folderId: targetFolderId }
        okMsg = ctx.ids.length > 1 ? `已移动 ${ctx.ids.length} 个文件` : '文件已移动'
      }
      this.moving = true
      this.httpPost(url, payload, (json) => {
        this.moving = false
        if (json.status === 200) {
          this.showMoveDialog = false
          this.toast(okMsg)
          this.loadFolders()
          if (ctx.type === 'folder') {
            this.loadSidebarFolders()
          }
          this.getFiles()
        } else {
          this.toast(json.message || '移动失败，请稍后重试', 'error')
        }
      })
    },

    /* -------------------- 标签管理 -------------------- */
    toggleTagFormColor (color) {
      this.tagForm.color = color
    },
    openTagCreate () {
      if (!this.loggedIn) {
        this.toast('请先登录后再管理标签', 'warning')
        return
      }
      this.tagForm = { id: 0, name: '', color: TAG_PALETTE[0], private: false }
      this.tagError = ''
      this.showTagForm = true
    },
    openTagEdit (tag) {
      this.tagForm = { id: tag.id, name: tag.name, color: tag.color || TAG_PALETTE[0], private: Boolean(tag.private) }
      this.tagError = ''
      this.showTagForm = true
    },
    submitTagForm () {
      const name = (this.tagForm.name || '').trim()
      if (!name) {
        this.tagError = '标签名称不能为空'
        return
      }
      if (this.tagSaving) {
        return
      }
      this.tagError = ''
      this.tagSaving = true
      const isEdit = !!this.tagForm.id
      const url = isEdit ? '/file/tags/update' : '/file/tags/create'
      const payload = isEdit
        ? { id: this.tagForm.id, name, color: this.tagForm.color }
        : { name, color: this.tagForm.color, private: Boolean(this.tagForm.private) }
      this.httpPost(url, payload, (json) => {
        this.tagSaving = false
        if (json.status === 200) {
          this.showTagForm = false
          this.toast(isEdit ? '标签已更新' : '标签已创建')
          this.loadTags()
          this.getFiles()
        } else {
          this.tagError = json.message || '操作失败，请稍后重试'
        }
      })
    },
    createTagQuick (payload) {
      return new Promise((resolve) => {
        this.httpPost('/file/tags/create', payload, (json) => {
          if (json.status === 200 && json.data) {
            this.loadTags()
            resolve({ success: true, tag: json.data })
          } else {
            resolve({ success: false, message: json.message || '创建标签失败' })
          }
        })
      })
    },
    openTagDelete (tag) {
      this.tagDeleteTarget = tag
      this.showTagDelete = true
    },
    deleteTag () {
      if (this.deletingTag) {
        return
      }
      const id = this.tagDeleteTarget.id
      this.deletingTag = true
      this.$http.delete('/file/tags/delete', { id }, (json) => {
        this.deletingTag = false
        this.showTagDelete = false
        if (json.status === 200) {
          this.tagFilter = this.tagFilter.filter((tid) => tid !== id)
          this.toast('标签已删除')
          this.loadTags()
          this.getFiles()
        } else {
          this.toast(json.message || '删除标签失败', 'error')
        }
      })
    },
    openFileTags (item) {
      if (!this.loggedIn) {
        this.toast('请先登录后再管理标签', 'warning')
        return
      }
      this.tagAssignFileIds = [item.id]
      this.tagAssignFolderIds = []
      this.tagAssignMode = 'replace'
      // 继承自文件夹的标签不可在文件上直接移除，不进入初始选择
      this.tagAssignInitial = (item.tags || []).filter((t) => !t.inherited).map((t) => t.id)
      this.tagAssignLabel = item.uploadFilename
      this.tagAssignIcon = 'mdi-file-outline'
      this.tagAssignTitle = '设置文件标签'
      this.tagAssignSubtitle = '点击选择标签，保存后将替换该文件的全部标签（继承自文件夹的标签不受影响）'
      this.showTagAssign = true
    },
    openFolderTags (folder) {
      if (!this.loggedIn) {
        this.toast('请先登录后再管理标签', 'warning')
        return
      }
      this.tagAssignFileIds = []
      this.tagAssignFolderIds = [folder.id]
      this.tagAssignMode = 'replace'
      // 仅预选文件夹自身的标签；继承自上级的标签不可在此修改
      this.tagAssignInitial = (folder.tags || []).filter((t) => !t.inherited).map((t) => t.id)
      this.tagAssignLabel = folder.name
      this.tagAssignIcon = 'mdi-folder-outline'
      this.tagAssignTitle = '设置文件夹标签'
      this.tagAssignSubtitle = '标签对文件夹内全部子文件夹和文件生效；私有标签会让整个文件夹内容仅自己可见'
      this.showTagAssign = true
    },
    openBatchTags () {
      if (!this.loggedIn) {
        this.toast('请先登录后再管理标签', 'warning')
        return
      }
      if (!this.selectedIds.length) {
        return
      }
      this.tagAssignFileIds = [...this.selectedIds]
      this.tagAssignFolderIds = []
      this.tagAssignMode = 'add'
      this.tagAssignInitial = []
      this.tagAssignLabel = `已选择的 ${this.selectedIds.length} 个文件`
      this.tagAssignIcon = 'mdi-file-multiple-outline'
      this.tagAssignTitle = '批量添加标签'
      this.tagAssignSubtitle = '为所选文件追加标签，不会移除它们已有的标签'
      this.showTagAssign = true
    },
    confirmTagAssign (tagIds) {
      if (this.tagging) {
        return
      }
      this.tagging = true
      const isFolder = this.tagAssignFolderIds.length > 0
      const url = isFolder ? '/folder/tags/apply' : '/file/tags/apply'
      const payload = isFolder
        ? { folderIds: this.tagAssignFolderIds, tagIds, mode: this.tagAssignMode }
        : { fileIds: this.tagAssignFileIds, tagIds, mode: this.tagAssignMode }
      this.httpPost(url, payload, (json) => {
        this.tagging = false
        if (json.status === 200) {
          this.showTagAssign = false
          this.toast('标签已更新')
          this.loadTags()
          if (isFolder) {
            this.loadFolders()
            this.loadSidebarFolders()
          }
          this.getFiles()
        } else {
          this.toast(json.message || '标签更新失败', 'error')
        }
      })
    },

    /* -------------------- 文件操作 -------------------- */
    openRenameDialog (item) {
      this.renameTarget = { ...item }
      this.newName = item.uploadFilename
      this.renameError = ''
      this.showRename = true
    },
    submitRename () {
      const name = (this.newName || '').trim()
      if (!name) {
        this.renameError = '文件名不能为空'
        return
      }
      if (/[\\/:*?"<>|]/.test(name)) {
        this.renameError = '文件名不能包含 \\ / : * ? " < > |'
        return
      }
      if (name.length > 255) {
        this.renameError = '文件名过长，请控制在 255 个字符以内'
        return
      }
      this.renameError = ''
      if (this.renaming) {
        return
      }
      this.renaming = true
      this.httpPost('/file/rename', {
        ...this.renameTarget,
        uploadFilename: name,
        size: 0,
        createTime: 0
      }, (json) => {
        this.renaming = false
        if (json.status === 200) {
          this.showRename = false
          this.toast('重命名成功')
          this.getFiles()
        } else {
          this.renameError = json.message || '重命名失败'
        }
      })
    },
    openDeleteDialog (item) {
      this.deleteTarget = item
      this.deleteSubtitle = `将永久删除「${item.uploadFilename}」，同时移除关联的标签记录，删除后无法恢复`
      this.showDeleteDialog = true
    },
    deleteFile () {
      if (!this.deleteTarget.id || this.deleting) {
        return
      }
      this.deleting = true
      const payload = { ...this.deleteTarget, size: 0, createTime: 0 }
      this.httpDelete('/file/delete', payload, (json) => {
        this.deleting = false
        this.showDeleteDialog = false
        if (json.status === 200) {
          this.toast('删除成功')
          this.refresh()
        } else {
          this.toast(json.message || '删除失败', 'error')
        }
      })
    },
    openBatchDelete () {
      if (!this.selectedIds.length) {
        return
      }
      this.showBatchDelete = true
    },
    deleteBatch () {
      if (this.deletingBatch) {
        return
      }
      this.deletingBatch = true
      this.httpPost('/file/batch/delete', { ids: [...this.selectedIds] }, (json) => {
        this.deletingBatch = false
        this.showBatchDelete = false
        if (json.status === 200) {
          const deleted = (json.data && json.data.deleted) || 0
          this.toast(`已删除 ${deleted} 个文件`)
          this.refresh()
        } else {
          this.toast(json.message || '批量删除失败，请稍后重试', 'error')
        }
      })
    },

    /* -------------------- 分享（沿用原有逻辑） -------------------- */
    checkLogin () {
      this.httpGet('/login/check', (json) => {
        this.loggedIn = json.status === 200
        this.ipWhitelisted = json.ipWhitelisted === true
        this.showShareBtn = this.loggedIn
      })
    },
    openShareDialog (item) {
      const isPrivate = Array.isArray(item.tags) && item.tags.some((t) => t && t.private)
      this.shareItem = {
        ...item,
        haveUserSeeKey: Boolean(item.haveUserSeeKey) || isPrivate,
        userSeeKey: item.userSeeKey || ''
      }
      this.showShareDialog = true
    },
    buildShareInfo (url, password) {
      let info = `链接：${location.origin}/#/share/file/${url}`
      if (password) {
        info += `\n密码：${password}`
      }
      return info
    },
    submitShare () {
      if (this.shareItem.haveUserSeeKey && !this.shareItem.userSeeKey) {
        this.toast('请填写访问密码，或关闭密码保护', 'warning')
        return
      }
      if (this.sharing) {
        return
      }
      this.sharing = true
      this.httpPost('/public/file', {
        ...this.shareItem,
        size: 0,
        createTime: 0
      }, (json) => {
        this.sharing = false
        if (json.data) {
          this.successShareInfo = this.buildShareInfo(
            json.data.url,
            this.shareItem.haveUserSeeKey ? this.shareItem.userSeeKey : ''
          )
          this.showShareDialog = false
          this.showSuccessDialog = true
          this.getFiles()
        } else {
          this.toast(json.message || '分享失败', 'error')
        }
      })
    },
    showShareStatus (item) {
      this.statusItem = item
      this.successShareInfo = this.buildShareInfo(
        item.url,
        item.haveUserSeeKey ? item.userSeeKey : ''
      )
      this.showStatusDialog = true
    },
    cancelShare () {
      if (this.cancelling) {
        return
      }
      this.cancelling = true
      this.httpPost('/public/file/cancel', {
        ...this.statusItem,
        size: 0,
        createTime: 0
      }, (json) => {
        this.cancelling = false
        this.showStatusDialog = false
        if (json.data) {
          this.toast('已取消分享')
          this.getFiles()
        } else {
          this.toast('取消失败，请稍后重试', 'error')
        }
      })
    },
    async copy () {
      const ok = await copyText(this.successShareInfo)
      this.toast(ok ? '已复制到剪贴板' : '复制失败，请手动选择内容复制', ok ? 'success' : 'error')
    },

    /* -------------------- 右键菜单 -------------------- */
    openCtx (event, kind, item) {
      this.ctxKind = kind
      this.ctxItem = item || {}
      this.ctxPos = [event.clientX, event.clientY]
      // 同一位置连续右键时先关闭再打开，确保菜单重新定位
      if (this.ctxShow) {
        this.ctxShow = false
        this.$nextTick(() => {
          this.ctxShow = true
        })
      } else {
        this.ctxShow = true
      }
    },
    onBlankCtx (event) {
      // 行 / 卡片 / 按钮等交互元素上的右键由各自处理器接管
      if (event.target.closest('.file-tr, .file-tile, .folder-tile, button, a, input, .v-selection-control')) {
        return
      }
      this.openCtx(event, 'blank', {})
    },
    onCtxSelect (key) {
      const item = this.ctxItem || {}
      switch (key) {
        case 'preview':
          this.openPreview(item)
          break
        case 'download':
          this.triggerDownload(item)
          break
        case 'share':
          this.openShareDialog(item)
          break
        case 'status':
          this.showShareStatus(item)
          break
        case 'copyLink':
          this.copyShareLink(item)
          break
        case 'rename':
          if (this.ctxKind === 'folder') {
            this.openFolderRename(item)
          } else {
            this.openRenameDialog(item)
          }
          break
        case 'move':
          if (this.ctxKind === 'folder') {
            this.openFolderMove(item)
          } else {
            this.openFileMove(item)
          }
          break
        case 'tags':
          if (this.ctxKind === 'folder') {
            this.openFolderTags(item)
          } else {
            this.openFileTags(item)
          }
          break
        case 'locate':
          this.openFolder(item.folderId || 0)
          break
        case 'delete':
          if (this.ctxKind === 'folder') {
            this.openFolderDelete(item)
          } else {
            this.openDeleteDialog(item)
          }
          break
        case 'open':
          this.openFolder(item.id)
          break
        case 'batchMove':
          this.openBatchMove()
          break
        case 'batchTags':
          this.openBatchTags()
          break
        case 'batchDelete':
          this.openBatchDelete()
          break
        case 'batchDownload':
          this.downloadSelected()
          break
        case 'clearSelection':
          this.clearSelection()
          break
        case 'newFolder':
          this.openFolderCreate()
          break
        case 'upload':
          this.chooseFiles()
          break
        case 'refresh':
          this.refresh()
          break
        case 'selectAll':
          this.selectedIds = this.files.map((f) => f.id)
          break
        case 'toggleView':
          this.viewMode = this.viewMode === 'list' ? 'grid' : 'list'
          this.onViewModeChange(this.viewMode)
          break
      }
    },
    async copyShareLink (item) {
      const info = this.buildShareInfo(item.url, item.haveUserSeeKey ? item.userSeeKey : '')
      const ok = await copyText(info)
      this.toast(ok ? '分享链接已复制' : '复制失败，请手动复制', ok ? 'success' : 'error')
    },

    /* -------------------- 行交互：单击选中 / 双击打开 -------------------- */
    isInteractiveTarget (event) {
      return !!(event.target && event.target.closest(
        'a, button, input, .v-selection-control, .v-chip, .tag-chip, .v-menu, .v-overlay__content'
      ))
    },
    onRowClick (event, item) {
      if (this.isInteractiveTarget(event)) {
        return
      }
      this.toggleSelect(item.id)
    },
    onRowDblClick (event, item) {
      if (this.isInteractiveTarget(event)) {
        return
      }
      this.openPreview(item)
    },
    openPreview (item) {
      if (!item || !item.path) {
        return
      }
      window.open(this.inlineUrl(item), '_blank', 'noopener')
    },
    triggerDownload (item) {
      if (!item || !item.path) {
        return
      }
      const a = document.createElement('a')
      a.href = this.attachmentUrl(item)
      a.download = item.uploadFilename || ''
      a.rel = 'noopener'
      document.body.appendChild(a)
      a.click()
      a.remove()
    },
    downloadSelected () {
      const items = this.files.filter((f) => this.selectedIds.includes(f.id))
      items.forEach((item, idx) => {
        window.setTimeout(() => this.triggerDownload(item), idx * 350)
      })
      if (items.length > 1) {
        this.toast(`已开始下载 ${items.length} 个文件，如被浏览器拦截请允许批量下载`, 'info')
      }
    },

    /* -------------------- 键盘快捷键 -------------------- */
    onGlobalKeydown (event) {
      const target = event.target
      const tag = target && target.tagName
      if (tag === 'INPUT' || tag === 'TEXTAREA' || (target && target.isContentEditable)) {
        return
      }
      // 弹窗 / 菜单打开时不拦截按键
      if (this.ctxShow || document.querySelector('.v-overlay--active')) {
        return
      }
      const key = event.key
      if ((event.ctrlKey || event.metaKey) && (key === 'a' || key === 'A')) {
        if (this.files.length) {
          event.preventDefault()
          this.selectedIds = this.files.map((f) => f.id)
        }
        return
      }
      if (key === 'Delete') {
        if (this.selectedIds.length) {
          event.preventDefault()
          this.openBatchDelete()
        }
        return
      }
      if (key === 'F2') {
        if (this.selectedIds.length === 1) {
          const file = this.files.find((f) => f.id === this.selectedIds[0])
          if (file) {
            event.preventDefault()
            this.openRenameDialog(file)
          }
        }
        return
      }
      if (key === 'Enter') {
        if (this.selectedIds.length === 1) {
          const file = this.files.find((f) => f.id === this.selectedIds[0])
          if (file) {
            event.preventDefault()
            this.openPreview(file)
          }
        }
        return
      }
      if (key === 'Escape') {
        this.clearSelection()
      }
    },

    /* -------------------- 拖拽：移动文件到文件夹 -------------------- */
    onDragStart (event, item) {
      const ids = this.selectedIds.includes(item.id) ? [...this.selectedIds] : [item.id]
      this.dragIds = ids
      if (event.dataTransfer) {
        event.dataTransfer.effectAllowed = 'move'
        event.dataTransfer.setData('application/x-share-files', JSON.stringify(ids))
      }
    },
    onDragEnd () {
      this.dragIds = []
      this.dropFolderId = 0
    },
    onFolderDragOver (event, folder) {
      const internal = this.dragIds.length > 0
      if (!internal && !this.hasDragFiles(event)) {
        return
      }
      if (event.dataTransfer) {
        event.dataTransfer.dropEffect = internal ? 'move' : 'copy'
      }
      this.dropFolderId = folder.id
    },
    onFolderDragLeave (folder) {
      if (this.dropFolderId === folder.id) {
        this.dropFolderId = 0
      }
    },
    onFolderDrop (event, folder) {
      let ids = this.dragIds
      if (event.dataTransfer) {
        try {
          const raw = event.dataTransfer.getData('application/x-share-files')
          if (raw) {
            ids = JSON.parse(raw)
          }
        } catch (e) {
          // 忽略非法拖拽数据
        }
      }
      this.dropFolderId = 0
      this.dragIds = []
      this.dragDepth = 0
      this.dragActive = false
      if (Array.isArray(ids) && ids.length) {
        this.doMoveFiles(ids, folder.id)
        return
      }
      // 外部文件直接拖到文件夹卡片上：上传到该文件夹
      const files = event.dataTransfer ? Array.from(event.dataTransfer.files || []) : []
      if (files.length) {
        this.uploadFiles(files, folder.id)
      }
    },
    doMoveFiles (ids, folderId) {
      this.httpPost('/file/batch/move', { ids, folderId }, (json) => {
        if (json.status === 200) {
          this.toast(ids.length > 1 ? `已移动 ${ids.length} 个文件` : '文件已移动')
          this.selectedIds = []
          this.loadFolders()
          this.getFiles()
        } else {
          this.toast(json.message || '移动失败，请稍后重试', 'error')
        }
      })
    },

    /* -------------------- 拖拽：外部文件上传 -------------------- */
    hasDragFiles (event) {
      const types = event.dataTransfer && event.dataTransfer.types
      return !!types && Array.from(types).includes('Files')
    },
    onDragEnter (event) {
      // 访客（未登录且非白名单 IP）不展示拖拽上传提示层
      if (!this.canUpload || !this.hasDragFiles(event)) {
        return
      }
      this.dragDepth += 1
      this.dragActive = true
    },
    onDragOver (event) {
      if (this.dragActive && event.dataTransfer) {
        event.dataTransfer.dropEffect = 'copy'
      }
    },
    onDragLeave () {
      if (!this.dragActive) {
        return
      }
      this.dragDepth = Math.max(0, this.dragDepth - 1)
      if (this.dragDepth === 0) {
        this.dragActive = false
      }
    },
    onDrop (event) {
      this.dragDepth = 0
      this.dragActive = false
      if (!event.dataTransfer) {
        return
      }
      const files = Array.from(event.dataTransfer.files || [])
      if (!files.length) {
        return
      }
      if (this.isGlobalScope) {
        this.toast('请先退出搜索 / 筛选，进入具体文件夹后再拖拽上传', 'warning')
        return
      }
      this.uploadFiles(files)
    }
  }
}
</script>

<style scoped>
.file-manager-page {
  max-width: 1440px;
  /* 页面级边框令牌：用带透明度的深灰代替纯黑，按层级取深浅 */
  --fm-border: rgba(15, 23, 42, 0.08);
  --fm-border-strong: rgba(15, 23, 42, 0.16);
  --fm-hover: rgba(15, 23, 42, 0.04);
}

@media (min-width: 960px) {
  .file-manager-page {
    padding-left: 20px;
    padding-right: 20px;
  }
}

.drive-shell {
  position: relative;
  overflow: hidden;
  border-radius: 20px;
  border: 1px solid var(--fm-border);
  background: rgb(var(--v-theme-surface));
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04), 0 12px 32px rgba(15, 23, 42, 0.05);
}

/* 顶部栏：标题、容量与主操作 */
.drive-topbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px 20px;
  padding: 16px 20px;
  background: linear-gradient(180deg, rgba(var(--v-theme-primary), 0.045), transparent);
}

.drive-topbar__brand {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.drive-brand-icon {
  flex-shrink: 0;
}

.drive-topbar__titles {
  min-width: 0;
}

.drive-topbar__title {
  font-size: 18px;
  font-weight: 700;
  line-height: 1.3;
  letter-spacing: 0.01em;
  color: rgba(var(--v-theme-on-surface), 0.9);
}

.drive-topbar__sub {
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  margin-top: 2px;
}

.drive-topbar__stats {
  flex: 1 1 280px;
  min-width: 0;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 10px 14px;
}

.storage-meter {
  flex: 0 1 220px;
  min-width: 190px;
}

.storage-meter__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 5px;
  font-size: 11.5px;
  color: rgba(var(--v-theme-on-surface), 0.58);
  white-space: nowrap;
}

.storage-meter__used {
  display: inline-flex;
  align-items: center;
  gap: 3px;
}

.storage-meter__avail {
  opacity: 0.8;
}

.topbar-chips {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.drive-topbar__actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.upload-progress {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 20px;
  border-top: 1px solid var(--fm-border);
  background: rgba(var(--v-theme-primary), 0.03);
}

.upload-progress__bar {
  max-width: 320px;
  flex: 1;
}

/* 拖拽上传提示层 */
.drop-overlay {
  position: absolute;
  inset: 0;
  z-index: 30;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(var(--v-theme-primary), 0.06);
  border: 2px dashed rgba(var(--v-theme-primary), 0.55);
  border-radius: inherit;
  pointer-events: none;
  backdrop-filter: blur(2px);
}

.drop-overlay__box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 28px 40px;
  border-radius: 16px;
  background: rgba(var(--v-theme-surface), 0.92);
  box-shadow: 0 8px 32px rgba(15, 23, 42, 0.14);
}

.drop-overlay__title {
  font-size: 15px;
  font-weight: 600;
}

.drop-overlay__sub {
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.55);
}

.drive-body {
  display: flex;
  align-items: stretch;
  min-height: 580px;
  border-top: 1px solid var(--fm-border);
}

/* 侧边栏 */
.drive-sidebar {
  width: 232px;
  flex-shrink: 0;
  padding: 16px 12px;
  border-right: 1px solid var(--fm-border);
  background: linear-gradient(
    180deg,
    rgba(var(--v-theme-surface-light), 0.55),
    rgba(var(--v-theme-surface-light), 0.18)
  );
}

.sidebar-block + .sidebar-block {
  margin-top: 18px;
}

.sidebar-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 8px 8px;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: rgba(var(--v-theme-on-surface), 0.45);
}

.sidebar-list {
  padding: 0;
  border-radius: 12px;
  /* v-list 默认带白色卡片背景，会盖住侧栏的浅色底 */
  background: transparent;
  box-shadow: none;
}

.sidebar-list :deep(.v-list-item) {
  min-height: 38px;
  margin-bottom: 2px;
  padding: 0 10px;
}

.sidebar-list :deep(.v-list-item--active) {
  font-weight: 600;
}

.sidebar-item-title {
  font-size: 13.5px !important;
  font-weight: 500;
}

/* 侧边栏文件夹目录树 */
.folder-tree {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px solid var(--fm-border);
  display: flex;
  flex-direction: column;
  gap: 1px;
  max-height: 44vh;
  overflow-y: auto;
  overflow-x: hidden;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: rgba(15, 23, 42, 0.18) transparent;
}

.folder-tree::-webkit-scrollbar {
  width: 6px;
}

.folder-tree::-webkit-scrollbar-thumb {
  background: rgba(15, 23, 42, 0.16);
  border-radius: 3px;
}

.folder-tree::-webkit-scrollbar-thumb:hover {
  background: rgba(15, 23, 42, 0.28);
}

.folder-tree__loading {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 4px 8px;
}

.folder-tree__skeleton {
  height: 12px;
  border-radius: 6px;
  background: linear-gradient(
    90deg,
    rgba(15, 23, 42, 0.05),
    rgba(15, 23, 42, 0.1),
    rgba(15, 23, 42, 0.05)
  );
  background-size: 200% 100%;
  animation: folder-tree-shimmer 1.4s ease infinite;
}

@keyframes folder-tree-shimmer {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}

.folder-tree-row {
  display: flex;
  align-items: center;
  gap: 2px;
  min-height: 32px;
  padding-right: 8px;
  border-radius: 8px;
  cursor: pointer;
  outline: none;
  user-select: none;
  font-size: 13px;
  color: rgba(var(--v-theme-on-surface), 0.82);
  transition: background 0.15s ease, color 0.15s ease;
}

.folder-tree-row:hover {
  background: var(--fm-hover);
}

.folder-tree-row:focus-visible {
  background: var(--fm-hover);
  box-shadow: 0 0 0 2px rgba(var(--v-theme-primary), 0.3);
}

.folder-tree-row--active,
.folder-tree-row--active:hover {
  background: rgba(var(--v-theme-primary), 0.1);
  box-shadow: inset 2px 0 0 rgb(var(--v-theme-primary));
  color: rgb(var(--v-theme-primary));
  font-weight: 600;
}

.folder-tree-row__arrow {
  flex: 0 0 20px;
  width: 20px;
  height: 20px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: rgba(var(--v-theme-on-surface), 0.48);
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}

.folder-tree-row__arrow:hover {
  background: rgba(var(--v-theme-on-surface), 0.08);
  color: rgba(var(--v-theme-on-surface), 0.82);
}

.folder-tree-row__arrow--empty,
.folder-tree-row__arrow--empty:hover {
  background: transparent;
  cursor: default;
}

.folder-tree-row__icon {
  flex-shrink: 0;
}

.folder-tree-row__name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.folder-tree__empty {
  padding: 4px 10px 6px;
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.5);
}

.tag-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.tag-filter {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 36px;
  padding: 6px 4px 6px 10px;
  border-radius: 10px;
  cursor: pointer;
  transition: background 0.15s ease, opacity 0.15s ease, box-shadow 0.15s ease;
  user-select: none;
  outline: none;
}

.tag-filter:hover,
.tag-filter:focus-visible {
  background: rgba(var(--v-theme-primary), 0.07);
}

.tag-filter--active {
  background: rgba(var(--v-theme-primary), 0.1);
  box-shadow: inset 2px 0 0 rgb(var(--v-theme-primary));
  font-weight: 600;
}

.tag-filter--inactive {
  opacity: 0.5;
}

.tag-filter__dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
  box-shadow: 0 0 0 2px rgba(var(--v-theme-surface), 0.9);
}

.tag-filter__lock {
  color: rgba(var(--v-theme-on-surface), 0.4);
  flex-shrink: 0;
}

.tag-filter__name {
  flex: 1;
  min-width: 0;
  font-size: 13.5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tag-filter__count {
  font-size: 11.5px;
  color: rgba(var(--v-theme-on-surface), 0.45);
  min-width: 16px;
  text-align: right;
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}

.sidebar-empty {
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.5);
  padding: 2px 10px;
  display: flex;
  align-items: center;
  gap: 2px;
  flex-wrap: wrap;
}

/* 主区域 */
.drive-main {
  flex: 1;
  min-width: 0;
  padding: 16px 20px 24px;
  background: rgb(var(--v-theme-surface));
}

.drive-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.drive-toolbar__path {
  flex: 1;
  min-width: 160px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px;
  min-height: 40px;
}

.path-node {
  border: none;
  background: transparent;
  padding: 5px 9px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  color: rgb(var(--v-theme-primary));
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: background 0.15s ease;
}

.path-node:hover:not(:disabled) {
  background: rgba(var(--v-theme-primary), 0.08);
}

.path-node--current {
  color: rgba(var(--v-theme-on-surface), 0.88);
  font-weight: 700;
  cursor: default;
}

.path-node--drop {
  background: rgba(var(--v-theme-primary), 0.14);
  box-shadow: 0 0 0 2px rgba(var(--v-theme-primary), 0.3);
}

.path-sep {
  color: rgba(var(--v-theme-on-surface), 0.3);
  flex-shrink: 0;
}

.path-current {
  font-size: 14px;
  font-weight: 700;
  color: rgba(var(--v-theme-on-surface), 0.88);
  padding: 4px;
}

.drive-toolbar__actions {
  display: flex;
  align-items: center;
}

.drive-search {
  width: 300px;
  max-width: 100%;
  flex: 0 1 300px;
}

.drive-filters {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 12px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--fm-border);
}

.filter-select {
  max-width: 160px;
  flex: 0 1 160px;
}

.filter-select--sort {
  max-width: 190px;
  flex-basis: 190px;
}

/* 视图切换：无边框的浅灰分段控件，按钮放大到舒适的可点击尺寸 */
.view-toggle {
  padding: 3px;
}

.view-toggle :deep(.v-btn) {
  min-width: 36px;
  height: 32px;
  border-radius: 8px;
}

/* 未勾选的复选框图标默认接近纯黑，改为中性灰（对比度仍满足 3:1） */
.file-manager-page :deep(.v-selection-control:not(.v-selection-control--checked):not(.v-selection-control--indeterminate) .v-icon) {
  color: rgba(15, 23, 42, 0.45);
}

.active-filters {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 12px;
  padding: 8px 10px;
  border-radius: 12px;
  background: rgba(var(--v-theme-primary), 0.04);
  border: 1px dashed rgba(var(--v-theme-primary), 0.2);
}

.batch-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  background: rgba(var(--v-theme-primary), 0.07);
  border: 1px solid rgba(var(--v-theme-primary), 0.2);
  border-radius: 14px;
  padding: 10px 14px;
  margin-top: 12px;
}

.batch-bar__text {
  font-size: 13px;
  color: rgba(var(--v-theme-on-surface), 0.82);
}

/* 文件夹 */
.folder-section {
  margin-top: 18px;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
  font-size: 12.5px;
  font-weight: 700;
  letter-spacing: 0.03em;
  color: rgba(var(--v-theme-on-surface), 0.55);
}

.section-title__count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  height: 20px;
  padding: 0 6px;
  border-radius: 999px;
  background: rgba(var(--v-theme-on-surface), 0.08);
  font-size: 11px;
  font-weight: 600;
}

.folder-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 12px;
  margin-bottom: 20px;
}

/* 卡片默认只保留一层极浅的描边，悬停时靠阴影抬升，而不是加深边框 */
.folder-tile,
.file-tile {
  border-color: var(--fm-border) !important;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  transition: border-color 0.2s ease, box-shadow 0.2s ease, transform 0.2s ease;
}

.folder-tile {
  display: flex;
  align-items: center;
  padding: 4px 4px 4px 12px;
  border-radius: 14px;
}

.folder-tile:hover {
  border-color: var(--fm-border-strong) !important;
  box-shadow: 0 8px 20px rgba(15, 23, 42, 0.08);
  transform: translateY(-1px);
}

/* 拖入目标态优先级高于悬停态 */
.folder-tile.folder-tile--drop {
  border-color: rgb(var(--v-theme-primary)) !important;
  background: rgba(var(--v-theme-primary), 0.07);
  box-shadow: 0 0 0 2px rgba(var(--v-theme-primary), 0.22);
}

.folder-tile__main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 4px 10px 0;
  cursor: pointer;
}

.folder-tile__info {
  min-width: 0;
}

.folder-tile__name {
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.folder-tile__meta {
  font-size: 12px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  margin-top: 2px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.folder-tile__lock {
  margin-left: 3px;
  vertical-align: -1px;
  color: rgba(var(--v-theme-on-surface), 0.55);
}

.folder-tile__tags {
  margin-top: 4px;
  overflow: hidden;
  max-height: 22px;
}

/* 文件列表视图 */
.file-table {
  margin-top: 16px;
}

.file-table__head,
.file-tr {
  display: grid;
  grid-template-columns: 40px minmax(0, 1fr) 190px 92px 146px 132px;
  align-items: center;
  column-gap: 12px;
}

/*
 * 关键修复：Vuetify 的 v-selection-control 根节点自带 grid-area: control，
 * 作为自定义网格的直接子项时会被排入末尾的隐式轨道，导致整行单元格左移一列、
 * 文件名列被挤进复选框列而显示不出来。这里显式重置为自动布局。
 */
.file-table__head > :deep(.v-selection-control),
.file-tr > :deep(.v-selection-control) {
  grid-area: auto;
}

.file-table__head {
  padding: 0 14px 10px;
  margin-bottom: 10px;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: rgba(var(--v-theme-on-surface), 0.5);
  border-bottom: 1px solid var(--fm-border);
}

.file-table__head .col-size,
.file-table__head .col-actions {
  text-align: right;
  padding-right: 6px;
}

/* 行不描边，靠悬停底色标识可点击范围（与主流网盘的文件列表一致）；
   预留 1px 透明边框，避免切换状态时行高跳动 */
.file-rows {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.file-tr {
  min-height: 60px;
  padding: 10px 14px;
  border: 1px solid transparent;
  border-radius: 12px;
  background: transparent;
  transition: background 0.16s ease, box-shadow 0.16s ease;
  cursor: pointer;
  user-select: none;
}

.file-tr:hover {
  background: var(--fm-hover);
}

.file-tr:hover .file-name-cell__name {
  color: rgb(var(--v-theme-primary));
}

.file-tr--selected {
  background: rgba(var(--v-theme-primary), 0.08);
  box-shadow: inset 3px 0 0 rgb(var(--v-theme-primary));
}

.file-name-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.file-name-cell__body {
  min-width: 0;
  flex: 1;
}

.file-name-cell__name {
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-name-cell__sub {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 3px;
  min-height: 18px;
}

.file-chip {
  height: 20px !important;
  font-size: 11px !important;
}

.file-chip--clickable {
  cursor: pointer;
}

.file-folder-hint {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-size: 11.5px;
  color: rgba(var(--v-theme-on-surface), 0.5);
}

.file-meta-mobile {
  display: none;
  font-size: 11.5px;
  color: rgba(var(--v-theme-on-surface), 0.5);
}

.col-tags {
  min-width: 0;
}

.tag-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.tag-chips--center {
  justify-content: center;
}

.tag-chip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 1px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  line-height: 18px;
  max-width: 110px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tag-chip--more {
  background: rgba(var(--v-theme-on-surface), 0.08);
  color: rgba(var(--v-theme-on-surface), 0.6);
}

.col-size,
.col-time {
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.6);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-variant-numeric: tabular-nums;
}

.col-size {
  text-align: right;
  padding-right: 6px;
}

.col-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

/* 分页 */
.pagination-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid var(--fm-border);
}

.pagination-bar__info {
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  font-variant-numeric: tabular-nums;
}

/* 文件网格视图 */
.file-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(196px, 1fr));
  gap: 12px;
  margin-top: 16px;
}

.file-tile {
  padding: 6px 10px 10px;
  display: flex;
  flex-direction: column;
  border-radius: 14px;
  cursor: pointer;
  user-select: none;
}

.file-tile:hover {
  border-color: var(--fm-border-strong) !important;
  box-shadow: 0 8px 20px rgba(15, 23, 42, 0.08);
  transform: translateY(-1px);
}

.file-tile--selected {
  border-color: rgba(var(--v-theme-primary), 0.45) !important;
  background: rgba(var(--v-theme-primary), 0.04);
  box-shadow: 0 0 0 1px rgba(var(--v-theme-primary), 0.2);
}

.file-tile__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 0 -6px;
}

.file-tile__body {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 6px;
  padding: 8px 4px 12px;
  min-width: 0;
}

.file-tile__name {
  font-size: 13.5px;
  font-weight: 600;
  width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-tile__meta {
  font-size: 11.5px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
  font-variant-numeric: tabular-nums;
}

.file-tile__foot {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px solid var(--fm-border);
  min-height: 36px;
}

/* 弹窗内通用 */
.rename-hint {
  margin-top: 8px;
  font-size: 12px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  word-break: break-all;
}

.target-box {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
}

.target-box__text {
  font-size: 13.5px;
  color: rgba(var(--v-theme-on-surface), 0.75);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.tag-colors {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.color-dot {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  padding: 0;
  opacity: 0.85;
}

.color-dot--active {
  border-color: rgba(var(--v-theme-on-surface), 0.75);
  opacity: 1;
  transform: scale(1.08);
}

.share-file-box {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
}

.share-file-box__info {
  min-width: 0;
}

.share-file-box__name {
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.share-file-box__meta {
  font-size: 12px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  margin-top: 2px;
}

.share-option-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 40px;
}

.share-option-label {
  font-size: 14px;
  font-weight: 500;
}

.share-link {
  padding: 12px 14px;
  border-radius: 12px;
  background: rgba(var(--v-theme-primary), 0.06);
  border: 1px solid rgba(var(--v-theme-primary), 0.18);
  font-size: 13px;
  line-height: 1.7;
  color: rgba(var(--v-theme-on-surface), 0.85);
  word-break: break-all;
  white-space: pre-wrap;
  user-select: all;
}

.share-link-section__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 600;
}

.share-link-field :deep(input) {
  font-size: 12.5px;
}

.status-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 6px 0;
  font-size: 13.5px;
}

.status-label {
  width: 84px;
  flex-shrink: 0;
  color: rgba(var(--v-theme-on-surface), 0.55);
}

.status-value {
  flex: 1;
  min-width: 0;
  word-break: break-all;
}

.status-value--link {
  color: rgb(var(--v-theme-primary));
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.18s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* 响应式 */
@media (max-width: 1180px) {
  .file-table__head,
  .file-tr {
    grid-template-columns: 40px minmax(0, 1fr) 92px 146px 132px;
  }

  .col-tags {
    display: none;
  }
}

@media (max-width: 1100px) {
  .drive-topbar__stats {
    flex-basis: 100%;
    order: 3;
    justify-content: flex-start;
  }
}

@media (max-width: 960px) {
  .drive-body {
    flex-direction: column;
    min-height: auto;
  }

  .drive-sidebar {
    width: 100%;
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 8px 16px;
    border-right: none;
    border-bottom: 1px solid var(--fm-border);
    padding: 10px 12px;
    background: rgba(var(--v-theme-surface-light), 0.4);
  }

  .sidebar-block {
    flex: 1 1 auto;
    min-width: 0;
  }

  .sidebar-block + .sidebar-block {
    margin-top: 0;
  }

  .sidebar-title {
    padding-bottom: 4px;
  }

  .sidebar-list {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .sidebar-list :deep(.v-list-item) {
    flex: 0 0 auto;
    margin-bottom: 0;
    padding: 0 10px;
  }

  .sidebar-block--location .folder-tree {
    max-height: 200px;
    margin-top: 8px;
    padding-top: 6px;
  }

  .tag-list {
    flex-direction: row;
    flex-wrap: wrap;
    gap: 4px;
  }

  .tag-filter {
    min-height: 30px;
    padding: 4px 8px;
  }
}

@media (max-width: 720px) {
  .drive-topbar {
    padding: 12px;
    gap: 12px;
  }

  .drive-topbar__sub {
    display: none;
  }

  .drive-topbar__actions {
    width: 100%;
    justify-content: flex-end;
  }

  .drive-topbar__stats {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }

  .storage-meter {
    flex: 1 1 auto;
    width: auto;
    min-width: 0;
  }

  .drive-main {
    padding: 12px 12px 18px;
  }

  .drive-toolbar__actions {
    width: 100%;
  }

  .drive-search {
    width: 100%;
    flex: 1 1 100%;
    max-width: none;
  }

  .file-table__head {
    display: none;
  }

  .file-tr {
    grid-template-columns: 30px minmax(0, 1fr) auto;
    padding: 10px 10px;
    column-gap: 8px;
    min-height: 58px;
  }

  .col-size,
  .col-time {
    display: none;
  }

  .file-meta-mobile {
    display: inline;
  }

  .folder-grid {
    grid-template-columns: 1fr;
  }

  .file-grid {
    grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
    gap: 10px;
  }

  .filter-select,
  .filter-select--sort {
    flex: 1 1 140px;
    max-width: none;
  }

  .pagination-bar {
    justify-content: center;
  }

  .pagination-bar__info {
    width: 100%;
    text-align: center;
  }
}
</style>
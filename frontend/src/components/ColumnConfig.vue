<template>
  <div class="column-config">
    <!-- 列编辑工具栏 -->
    <div class="column-toolbar">
      <el-button type="primary">批量修改</el-button>
      <el-button>勾选启用</el-button>
      <el-button>列表顺序</el-button>
      <el-button>搜索顺序</el-button>
      <el-button type="success">全部启用</el-button>
    </div>

    <!-- 列编辑表格 -->
    <el-table
        ref="gridRef"
        :data="columnList"
        style="width: 100%"
        row-key="fieldName"
    >
      <el-table-column type="selection" width="55"/>
      <el-table-column type="index" label="序号" width="80"/>
      <el-table-column prop="fieldName" label="字段名称" width="150"/>
      <el-table-column prop="fieldDescription" label="字段描述" width="200"/>
      <el-table-column label="启用" width="80">
        <template #default="{ row }">
          <el-switch v-model="row.enabled"/>
        </template>
      </el-table-column>
      <el-table-column label="搜索项" width="80">
        <template #default="{ row }">
          <el-switch v-model="row.searchable"/>
        </template>
      </el-table-column>
      <el-table-column label="表单项" width="80">
        <template #default="{ row, $index }">
          <el-switch v-model="row.formItem"/>
        </template>
      </el-table-column>
      <el-table-column label="拖拽排序" width="60">
        <template #default>
          <el-icon class="drag-icon">
            <Sort/>
          </el-icon>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup>
import { ref, nextTick, onMounted, onUnmounted } from 'vue'
import { Sort } from '@element-plus/icons-vue'
import Sortable from 'sortablejs'

const props = defineProps({
  columnList: {
    type: Array,
    required: true
  }
})

const emit = defineEmits(['update:columnList'])

const gridRef = ref()
let sortableInstance = null

const initTableDrag = () => {
  if (!gridRef.value) return

  const tbody = gridRef.value.$el.querySelector('.el-table__body-wrapper tbody')
  if (!tbody) return

  sortableInstance = new Sortable(tbody, {
    animation: 150,
    handle: '.drag-icon',
    filter: '.disabled-drag',
    onFilter: function (evt) {
      const item = evt.item
      const rowData = props.columnList.find(item => item.fieldName === Number(evt.item.dataset.rowKey))
      if (rowData?.disabled) {
        evt.preventDefault()
      }
    },
    onEnd: (evt) => {
      const { oldIndex, newIndex } = evt
      if (oldIndex === newIndex) return
      
      const updatedList = [...props.columnList]
      const [movedItem] = updatedList.splice(oldIndex, 1)
      updatedList.splice(newIndex, 0, movedItem)
      
      emit('update:columnList', updatedList)
    }
  })
}

onMounted(() => {
  nextTick(() => {
    initTableDrag()
  })
})

onUnmounted(() => {
  if (sortableInstance) {
    sortableInstance.destroy()
  }
})
</script>

<style scoped>
.column-toolbar {
  margin-bottom: 15px;
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.column-toolbar .el-button {
  margin-right: 10px;
}

.drag-icon {
  cursor: move;
  color: #909399;
  transition: color 0.2s;
}

.drag-icon:hover {
  color: #409eff;
}

:deep(.el-table__row.disabled-drag) {
  cursor: not-allowed;
  background-color: #f5f7fa;
}
</style>
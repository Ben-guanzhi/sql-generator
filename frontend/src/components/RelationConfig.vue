<template>
  <div class="relation-config" v-if="selectedTables.length >= 2">
    <h3>关联关系配置</h3>
    <div class="relation-item" v-for="(relation, idx) in relationList" :key="idx">
      <el-row :gutter="10" align="middle" style="margin: 10px 0">
        <!-- 左表选择 -->
        <el-col :span="6">
          <el-select
              v-model="relation.leftTable"
              placeholder="选择左表"
              style="width: 100%"
          >
            <el-option
                v-for="table in selectedTables"
                :key="table.name"
                :label="getTableChineseName(table.name) + ' (' + table.name + ')'"
                :value="table.name"
            />
          </el-select>
        </el-col>

        <!-- 关联类型选择 -->
        <el-col :span="4">
          <el-select
              v-model="relation.joinType"
              placeholder="关联类型"
              style="width: 100%"
          >
            <el-option label="INNER JOIN" value="INNER JOIN"/>
            <el-option label="LEFT JOIN" value="LEFT JOIN"/>
            <el-option label="RIGHT JOIN" value="RIGHT JOIN"/>
            <el-option label="FULL JOIN" value="FULL JOIN"/>
          </el-select>
        </el-col>

        <!-- 右表选择 -->
        <el-col :span="6">
          <el-select
              v-model="relation.rightTable"
              placeholder="选择右表"
              style="width: 100%"
          >
            <el-option
                v-for="table in selectedTables"
                :key="table.name"
                :label="getTableChineseName(table.name) + ' (' + table.name + ')'"
                :value="table.name"
            />
          </el-select>
        </el-col>

        <!-- 移除关联项 -->
        <el-col :span="2">
          <el-button
              type="danger"
              size="small"
              :icon="Delete"
              @click="removeRelation(idx)"
          >
          </el-button>
        </el-col>
      </el-row>

      <!-- 关联条件配置 -->
      <el-row :gutter="10" style="margin: 10px 0 20px 0; padding-left: 10px">
        <el-col :span="7">
          <el-select
              v-model="relation.leftField"
              placeholder="左表字段"
              style="width: 100%"
              @change="autoMatchField(relation)"
          >
            <el-option
                v-for="field in getTableFields(relation.leftTable)"
                :key="field.name"
                :label="field.chineseName + ' (' + field.name + ')'"
                :value="field.name"
            />
          </el-select>
        </el-col>
        <el-col :span="2" style="text-align: center">
          <el-select v-model="relation.operator" style="width: 100%">
            <el-option label="=" value="="/>
            <el-option label="!=" value="!="/>
            <el-option label=">" value=">"/>
            <el-option label="<" value="<"/>
          </el-select>
        </el-col>
        <el-col :span="7">
          <el-select
              v-model="relation.rightField"
              placeholder="右表字段"
              style="width: 100%"
          >
            <el-option
                v-for="field in getTableFields(relation.rightTable)"
                :key="field.name"
                :label="field.chineseName + ' (' + field.name + ')'"
                :value="field.name"
            />
          </el-select>
        </el-col>
      </el-row>
    </div>

    <!-- 添加关联条件按钮 -->
    <el-button
        type="success"
        size="small"
        :icon="Plus"
        @click="addRelation"
        v-if="canAddRelation"
    >
      添加关联条件
    </el-button>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { Delete, Plus } from '@element-plus/icons-vue'

const props = defineProps({
  selectedTables: {
    type: Array,
    required: true
  },
  relationList: {
    type: Array,
    required: true
  }
})

const emit = defineEmits(['update:relationList'])

const removeRelation = (index) => {
  const updatedList = [...props.relationList]
  updatedList.splice(index, 1)
  emit('update:relationList', updatedList)
}

const addRelation = () => {
  if (props.selectedTables.length >= 2) {
    const newRelation = {
      leftTable: props.selectedTables[0].name,
      rightTable: props.selectedTables[1].name,
      joinType: 'INNER JOIN',
      leftField: '',
      operator: '=',
      rightField: ''
    }
    const updatedList = [...props.relationList, newRelation]
    emit('update:relationList', updatedList)
  }
}

const getTableFields = (tableName) => {
  // 这里应该从父组件获取表字段
  const table = props.selectedTables.find(item => item.name === tableName)
  return table ? table.fields : []
}

const getTableChineseName = (tableName) => {
  // 这里应该从父组件获取表的中文名称
  return tableName
}

const autoMatchField = (relation) => {
  if (!relation.leftField || !relation.rightTable) return
  const fieldCore = relation.leftField.includes('_')
      ? relation.leftField.split('_')[1]
      : relation.leftField
  const rightFields = getTableFields(relation.rightTable)
  const matchField = rightFields.find(field => field.name === fieldCore)
  if (matchField) {
    relation.rightField = matchField.name
  }
}

const canAddRelation = computed(() => {
  return props.selectedTables.length >= 2 && props.relationList.length < props.selectedTables.length - 1
})
</script>

<style scoped>
.relation-config {
  margin-bottom: 30px;
  padding: 15px;
  border: 1px solid #e6e6e6;
  border-radius: 8px;
}

.relation-item {
  padding: 15px;
  border: 1px solid #f0f0f0;
  border-radius: 6px;
  margin-bottom: 10px;
}

h3 {
  margin: 0 0 10px 0;
  color: #303133;
}
</style>
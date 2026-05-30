import Fuse from 'fuse.js';
import {pinyin} from 'pinyin-pro';

// 根据学生姓名直接模糊匹配
export function match_student_name(student_infos, arg) {
  const fuse = new Fuse(student_infos, {
    keys: ['Name'],
    threshold: 0.45,      // 模糊程度
    includeScore: true,  // 返回匹配分数
  });
  const result = fuse.search(arg)

  // 返回可能的学生数据
  const student_list = []
  result.forEach(item => {
    student_list.push(student_infos[item['refIndex']])
  })
  console.log(student_list)
  return student_list
}

// 根据学生拼音进行模糊匹配
export function match_student_name_by_pinyin(student_infos, arg) {
  const student_infos_copy = JSON.parse(JSON.stringify(student_infos));
  student_infos_copy.forEach(student => {
    student["Name"] = pinyin(student["Name"], {toneType: 'none'}).replace(/\s/g, '')
  })
  const fuse = new Fuse(student_infos_copy, {
    keys: ['Name'],
    threshold: 0.3,      // 模糊程度
    includeScore: true,  // 返回匹配分数
  });

  const result = fuse.search(pinyin(arg, {toneType: 'none'}).replace(/\s/g, ''))
  // 返回可能的学生数据
  const student_list = []
  result.forEach(item => {
    student_list.push(student_infos[item['refIndex']])
  })
  console.log(student_list)
  return student_list
}

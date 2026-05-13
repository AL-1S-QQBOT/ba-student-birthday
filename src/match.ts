import Fuse from 'fuse.js';
import {pinyin} from 'pinyin-pro';
import {get_student_birthday} from "./get_student_info";

// 根据学生姓名直接模糊匹配
export function match_student_name(student_info_list, arg) {
  const fuse = new Fuse(student_info_list, {
    keys: ['name'],
    threshold: 0.45,      // 模糊程度
    includeScore: true,  // 返回匹配分数
  });
  const result = fuse.search(arg)

  // 返回可能的学生数据
  const student_list = []
  result.forEach(item => {
    student_list.push(student_info_list[item['refIndex']])
  })
  console.log(student_list)
  return student_list
}

// 根据学生拼音进行模糊匹配
export function match_student_name_by_pinyin(student_info_list, arg) {
  const student_info_copy_list = JSON.parse(JSON.stringify(student_info_list));
  student_info_copy_list.forEach(info => {
    info.name = pinyin(info.name, {toneType: 'none'}).replace(/\s/g, '')
  })
  const fuse = new Fuse(student_info_copy_list, {
    keys: ['name'],
    threshold: 0.3,      // 模糊程度
    includeScore: true,  // 返回匹配分数
  });

  const result = fuse.search(pinyin(arg, {toneType: 'none'}).replace(/\s/g, ''))
  // 返回可能的学生数据
  const student_list = []
  result.forEach(item => {
    student_list.push(student_info_list[item['refIndex']])
  })
  console.log(student_list)
  return student_list
}

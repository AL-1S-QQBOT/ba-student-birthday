import {Context, Session} from "koishi";
import {Config} from "./index";
import {match_student_name} from "./match"

export function get_student_birthday(session: Session, arg: string, student_infos: { [x: string]: any }){
  const student_name = arg
  const info = student_infos[student_name]
  if (info) {
    const message = `📅 **${student_name}** 的生日信息
          🎂 生日：${info['生日']}
          📊 年龄：${info['年龄']}
          📏 身高：${info['身高']}
          🎨 画师：${info['画师']}
          📆 实装日期：${info['实装日期']}
          🏠 回忆大厅：${info['回忆大厅']}`
    session.send(message)
    return true
  } else {
    return false
  }
}

export function moon_get_student_birthday(session: Session, moon: string, student_infos: { [x: string]: any }){
  const moon_student_infos = []
  for (const [name, info] of Object.entries(student_infos)) {
    if (info['生日'].startsWith(moon)) {
      moon_student_infos.push({ name, info })
    }
  }

  if (moon_student_infos) {
    /*📅 **本月生日学生（8月）**
    🍰 8月5日 - 星野（16岁）
    🍰 8月12日 - 芹奈（15岁）
    🍰 8月20日 - 日富美（16岁）
    共3位学生本月过生日 🎉*/
    let message = `*📅 **${moon}生日学生**`
    for (const student_info of moon_student_infos) {
      const birthday_string = `🍰 ${student_info['info']['生日']} - ${student_info['name']}（${student_info['info']['年龄']}）`
      message += '\n' + birthday_string
    }
    message += '\n' + `共${moon_student_infos.length}位学生本月过生日 🎉`
    session.send(message)
  } else {
    session.send(`未找到符合要求的学生生日`)
  }
}

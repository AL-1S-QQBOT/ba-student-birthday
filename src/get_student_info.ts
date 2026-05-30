import {Context, Session} from "koishi";

export function get_student_birthday(session: Session, arg: string, student_infos: []) {
  const student_name = arg

  for (const i in student_infos) {
    let student = student_infos[i]
    if (student["Name"] == student_name) {
      const message = `📅 ${student_name}的生日信息\n📊 年龄：${student['Age']}\n🎂 生日：${student['Birthday']}`
      session.send(message)
      return true
    }
  }
  return false
}

export function moon_get_student_birthday(session: Session, month: string, student_infos: []) {
  const month_student_infos = []
  for (const i in student_infos) {
    let student = student_infos[i]
    if (String(student["Birthday"]).startsWith(month)) {
      console.log(month)
      month_student_infos.push(student)
    }
  }

  if ((month_student_infos).length != 0) {
    /*📅 **本月生日学生（8月）**
    🍰 8月5日 - 星野（16岁）
    🍰 8月12日 - 芹奈（15岁）
    🍰 8月20日 - 日富美（16岁）
    共3位学生本月过生日 🎉*/
    let message = `📅 ${month}生日学生`
    for (const student of month_student_infos) {
      const birthday_string = `🍰 ${student["Birthday"]} - ${student["Name"]}（${student["Age"]}）`
      message += '\n' + birthday_string
    }
    message += '\n' + `共${month_student_infos.length}位学生本月过生日 🎉`
    session.send(message)
  } else {
    session.send(`未找到符合要求的学生生日，请输入正确的日期`)
  }
}

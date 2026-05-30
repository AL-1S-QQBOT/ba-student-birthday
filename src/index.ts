import {Context, Schema} from 'koishi'
import {get_student_birthday, moon_get_student_birthday} from "./get_student_info";
import {match_student_name, match_student_name_by_pinyin} from "./match";

export const name = 'ba-student-birthday'

export interface Config {
}

export const Config: Schema<Config> = Schema.object({})

// 学生信息
const student_infos = require("./ba_stu_infos.json")
// 月份数组
const months = require("./months.json")

export function apply(ctx: Context, config: Config) {
  // write your plugin here
  ctx.command("生日 <query:string>", '查询学生生日\n例如：生日 爱丽丝、生日 1月、生日 一月')
    .action(async ({session}, query) => {
      // 判断是月还是学生姓名
      let result = getNameOrMonth(query)
      console.log(result)
      if (result.endsWith("月")) {
        moon_get_student_birthday(session, result, student_infos)
      }else {
        // 直接进行查找
        let boolean = get_student_birthday(session, result, student_infos)
        // 判断直接进行查找能否找到数据 若找不到则执行下面逻辑
        if (!boolean) {
          // 进行姓名模糊匹配
          let student_list = match_student_name(student_infos, result)
          if (student_list.length == 0) {
            // 进行姓名拼音的模糊匹配
            let pinyin_student_list = match_student_name_by_pinyin(student_infos, result)
            let message = getMessage(pinyin_student_list)
            session.send(message)
          }else {
            let message = getMessage(student_list)
            session.send(message)
          }
        }
      }
    })

}

function getNameOrMonth(query: string) {
  const now = new Date()
  const month = now.getMonth() + 1  // getMonth() 返回 0-11，所以要 +1
  if (query == "当月") {
    return month + "月"
  } else if (query == "上月") {
    return month - 1 < 1 ? 12 + "月" : month - 1 + "月"
  } else if (query == "下月") {
    return month + 1 > 12 ? 1 + "月" : month + 1 + "月"
  } else if (months[query]) {
    return query
  } else {
    return query
  }
}

function getMessage(student_list){
  let message = "🔍老师，请问您希望查询的学生是？"
  let num = 0
  for (const i in student_list) {
    message += `\n${++num}、${student_list[i]["Name"]}`
  }
  return message
}

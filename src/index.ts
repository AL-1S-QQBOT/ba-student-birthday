import {Context, Schema, Session} from 'koishi'
import {get_student_birthday, moon_get_student_birthday} from './get_student_info'
import {match_student_name, match_student_name_by_pinyin} from "./match";

export const name = 'ba-student-birthday'

export interface Config {}

export const Config: Schema<Config> = Schema.object({})

export function apply(ctx: Context, config: Config) {
  // write your plugin here

  const student_infos = require("./student_infos.json")
  const student_info_list = require("./student_info_list.json")

  ctx.on('message', (session) => {
    const content = session.content

    // 判断是否以 /生日 开头
    if (content.startsWith('/生日 ')) {
      // 获取本月日期
      const now = new Date()
      const month = now.getMonth();

      const arg = content.slice(4).trim()  // slice(4) 去掉 "/生日 "
      // 判断/生日 后的指令是月份还是学生姓名
      const monthRegex = /^(\d+)月$/
      const moon = monthRegex.exec(arg)
      if (moon) {
        if (1 <= parseInt(moon[1]) && parseInt(moon[1]) <= 12) {
          moon_get_student_birthday(session, moon[0], student_infos)
        } else {
          session.send(`请输入正确的月份（1-12月）`)
        }
      } else if (arg == '当月') {
        moon_get_student_birthday(session, String((month+1)%12), student_infos)
      } else if (arg == '下月') {
        moon_get_student_birthday(session, String((month+2)%12), student_infos)
      } else {
        // 进行匹配，匹配到了就直接查询，否则要先进行数据匹配
        const result = get_student_birthday(session, arg, student_infos)
        if (result == false) { //说明直接根据名称查询没有查询到指定数据，此时进入模糊查询
          const match_result = match_student_name(student_info_list, arg)
          if (!match_result || match_result.length === 0) {
            const pinyin_match_result = match_student_name_by_pinyin(student_info_list, arg)
            if (!pinyin_match_result || pinyin_match_result.length === 0) {
              session.send('没有你要查询的学生')
            }else {
              let message = '请问你要查询的学生是：'
              for (let j = 0; j < pinyin_match_result.length; j++) {
                message += `\n${j+1}.${pinyin_match_result[j]['name']}`
              }
              session.send(message)
            }
          }else {
            let message = '请问你要查询的学生是：'
            for (let j = 0; j < match_result.length; j++) {
              message += `\n${j+1}.${match_result[j]['name']}`
            }
            session.send(message)
          }
        }


      }
    }
  })

}

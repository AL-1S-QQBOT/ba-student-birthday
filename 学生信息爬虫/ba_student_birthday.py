import requests
import math
import json
from browser_automation import run

# 分组的步长（全局变量）
num = 10

def get_student_content_id(headers):
    url = "https://www.gamekee.com/v1/entry/treesByPid?pid=23941"

    dict = {}

    response = requests.get(url, headers=headers, timeout=6000)

    data = response.json().get("data")[0].get("child")

    for student in data:
        dict[student.get("name")] = student.get("content_id")

    return dict

def get_student_content_cdn(result, headers):
    for key, value in result.items():
        url = f"https://www.gamekee.com/v1/content/detail/{value}"
        data = requests.get(url, headers=headers).json().get("data").get("content_cdn")
        print(f"name:{key},cdn:{data}")

def read_json():
    try:
        with open('student_infos.json', 'r', encoding='utf-8') as file:
            data = json.load(file)
        return data
    except FileNotFoundError:
        return {}

def save_to_json_file(student_infos, filename):
    with open(filename, 'w', encoding='utf-8') as f:
        f.write(json.dumps(student_infos, ensure_ascii=False, indent=2))

def get_and_save_student_info(student_content_ids):
    student_ids_len = len(student_content_ids)

    # 判断已经保存了多少了学生信息
    student_info_dict = read_json()

    # 每次启动程序从上次保存到的地方进行爬取
    already_save = int(len(student_info_dict) / num)

    # 每个字典存num个，分成多个字典保存在一个列表中
    student_content_id_list = []
    for i in range(math.ceil(student_ids_len / num)):
        student_dict = {}
        for j in range(num):
            index = i * num + j
            if index > student_ids_len - 1:
                break
            student_name = list(student_content_ids.keys())[index]
            student_id = list(student_content_ids.values())[index]
            student_dict[student_name] = student_id

        student_content_id_list.append(student_dict)

    # 获取学生信息
    student_info_list = []
    for i in range(len(student_content_id_list) - already_save):
        student_infos = run(student_content_id_list[i + already_save])
        student_info_list.append(student_infos)

        for j in range(len(student_info_list)):
            for key, value in student_info_list[j].items():
                student_info_dict[key] = value

        print(student_info_dict)
        filename = "student_infos.json"
        save_to_json_file(student_info_dict, filename)

def check_get_and_save_student_info(check_student_content_ids, student_info_dict):
    check_student_ids_len = len(check_student_content_ids)
    num = 1
    # 每个字典存num个，分成多个字典保存在一个列表中
    student_content_id_list = []
    for i in range(math.ceil(check_student_ids_len / num)):
        student_dict = {}
        for j in range(num):
            index = i * num + j
            if index > check_student_ids_len - 1:
                break
            student_name = list(check_student_content_ids.keys())[index]
            student_id = list(check_student_content_ids.values())[index]
            student_dict[student_name] = student_id

        student_content_id_list.append(student_dict)

    # 获取学生信息
    student_info_list = []
    for student_content_ids in student_content_id_list:
        student_infos = run(student_content_ids)
        student_info_list.append(student_infos)

        for j in range(len(student_info_list)):
            for key, value in student_info_list[j].items():
                student_info_dict[key] = value

        filename = "student_infos_dict.json"
        save_to_json_file(student_info_dict, filename)

def check_student_info(student_content_ids):
    student_info_dict = read_json()
    check_student_content_ids = {}
    # 获取不正确的数据，重新查询并保存
    for key, value in student_info_dict.items():
        for item_key, item_value in value.items():
            if item_key == item_value:
                check_student_content_ids[key] = student_content_ids[key]

    if len(check_student_content_ids):
        print("数据有误，正在修改中...")
        check_get_and_save_student_info(check_student_content_ids, student_info_dict)
    else:
        print("学生信息无误...")

def remove_duplicates():
    student_info_dict = read_json()
    student_birthday_info_dict = {
        key: value
        for key, value in student_info_dict.items()
        if not key.endswith(')')
    }
    filename = "student_birthday_info.json"
    save_to_json_file(student_birthday_info_dict, filename)

def dict_to_list():
    student_info_dict = read_json()
    student_info_list = []
    for key, value in student_info_dict.items():
        student_info_list.append({"name": key, "info": value})
    filename = "student_info_list.json"
    save_to_json_file(student_info_list, filename)

def main():
    headers = {
        "Game-Alias": "ba",
        "Origin": "https://www.gamekee.com",
        "Referer": "https://www.gamekee.com/",  # CDN 请求的 referer 是首页
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36 Edg/148.0.0.0",
        "Accept": "application/json, text/plain, */*",
        "Accept-Encoding": "gzip, deflate, br, zstd",
        "Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8",
        "Sec-CH-UA": '"Chromium";v="148", "Microsoft Edge";v="148", "Not/A)Brand";v="99"',
        "Sec-CH-UA-Mobile": "?0",
        "Sec-CH-UA-Platform": '"Windows"',
        "Sec-Fetch-Dest": "empty",
        "Sec-Fetch-Mode": "cors",
        "Sec-Fetch-Site": "same-site",
        "Priority": "u=1, i",
        "Cookie": "wk_uuid=dec65dd4-b56a-46fa-b9df-b41c6b22d03e; _ga=GA1.1.1484824820.1776000263; viewport_height=732; wikiTheme=light; _c_WBKFRo=uhZADd3dh4qUUahHhbh2Pl3124Tb73KQRdiq3MJH; Hm_lvt_4e86461ca95817a955a0fd34fef28c67=1776579050,1776669128,1778484447,1778500494; HMACCOUNT=E02F7FD111A7340D; __qc_wId=402; ba_server_id=15; viewport_width=866; Hm_lpvt_4e86461ca95817a955a0fd34fef28c67=1778508662; _ga_4M9R3LQQS5=GS2.1.s1778508660$o8$g1$t1778508662$j58$l0$h0"
    }

    student_content_ids = get_student_content_id(headers)

    print(student_content_ids)

    # 获取并保存学生数据
    while True:
        try:
            print("\n开始获取学生数据...")
            get_and_save_student_info(student_content_ids)
            break
        except Exception as e:
            print("出现异常，正在重试中...")
    print("学生数据获取完成！")

    # 检查保存的数据有无问题
    while True:
        try:
            print("检查学生数据中...")
            check_student_info(student_content_ids)
            break
        except Exception as e:
            print("出现异常，正在重试中...")
    print("学生信息检查完毕！")

    print("学生生日信息去重中...")
    remove_duplicates()

    print("处理学生信息中...")
    dict_to_list()


if __name__ == "__main__":
    main()







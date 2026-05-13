from playwright.sync_api import sync_playwright

def get_student_info(context, url):
    page = context.new_page()

    page.goto(url, timeout=120000)
    page.wait_for_load_state("networkidle")

    print("正在查看学生档案...")
    page.wait_for_selector(".item-box:has-text('学生档案')", timeout=0)
    page.click(".item-box:has-text('学生档案')")
    page.wait_for_load_state("networkidle")

    print("获取学生档案信息中...")
    page.wait_for_selector(".role-detail .detail-list", timeout=0)

    student_info = {}

    try:
        # 年龄
        age = page.locator(".detail-list:has(.label:has-text('年龄')) .value").inner_text(timeout=0)
        student_info["年龄"] = age
        # print(f"年龄: {age}")
    except Exception as e:
        print(f"提取年龄失败: {e}")

    try:
        # 生日
        birthday = page.locator(".detail-list:has(.label:has-text('生日')) .value").inner_text(timeout=0)
        student_info["生日"] = birthday
        # print(f"生日: {birthday}")
    except Exception as e:
        print(f"提取生日失败: {e}")

    try:
        # 身高
        height = page.locator(".detail-list:has(.label:has-text('身高')) .value").inner_text(timeout=0)
        student_info["身高"] = height
        # print(f"身高: {height}")
    except Exception as e:
        print(f"提取身高失败: {e}")

    try:
        # 画师
        artist = page.locator(".detail-list:has(.label:has-text('画师')) .value").inner_text(timeout=0)
        student_info["画师"] = artist
        # print(f"画师: {artist}")
    except Exception as e:
        print(f"提取画师失败: {e}")

    try:
        # 实装日期
        release_date = page.locator(".detail-list:has(.label:has-text('实装日期')) .value").inner_text(timeout=0)
        student_info["实装日期"] = release_date
        # print(f"实装日期: {release_date}")
    except Exception as e:
        print(f"提取实装日期失败: {e}")

    try:
        # 回忆大厅
        memory_hall = page.locator(".detail-list:has(.label:has-text('回忆大厅')) .value").inner_text(timeout=0)
        student_info["回忆大厅"] = memory_hall
        # print(f"回忆大厅: {memory_hall}")
    except Exception as e:
        print(f"提取回忆大厅失败: {e}")

    # 打印最终结果
    print("========== 学生档案 ==========")
    for key, value in student_info.items():
        print(f"{key}: {value}")

    # 可选：截图保存
    # page.screenshot(path="student_detail.png")
    # print("\n截图已保存到 student_detail.png")

    return student_info



def run(student_ids):
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel="msedge", headless=True)  # 先用有头模式调试

        student_infos = {}
        context = browser.new_context()
        for key, value in student_ids.items():
            url = f"https://www.gamekee.com/ba/tj/{value}.html"
            print(f"\nname:{key}, url:{url}")
            student_infos[key] = get_student_info(context, url)

        browser.close()

        return student_infos

package main

import "starter/model"

func noticeOperations(ops map[string]operation) {
	ops["GET /notices"] = operation{summary: "站内通知及本人已读状态", permission: model.NoticeList, paged: true, data: model.NoticePage{}}
	ops["POST /notices"] = operation{
		summary: "发布全员纯文本通知", permission: model.NoticePublish, data: model.Notice{},
		body: fields(object{"title": text(model.NoticeTitleLimit), "content": text(model.NoticeContentLimit)}, "title", "content"),
	}
	ops["PUT /notices/:id/read"] = operation{summary: "将站内通知标记为本人已读", permission: model.NoticeList}
}

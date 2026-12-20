参考：
https://www.geckoterminal.com/dex-api?utm_source=gt-apiguide&utm_medium=referral&utm_content=apiguide-swagger

Twitter 读取接口（`tw`）

TwitterAPI.io 已于 2026-12-19 [永久停服](https://twitterapi.io/)，原地址返回 HTTP 410。已有自定义地址的调用仍可使用 `NewTwUserTool`。如需单独使用 Blipbird：

```go
client := tw.NewBlipbirdUserTool(os.Getenv("BLIPBIRD_API_KEY"))
page, err := client.AdvancedSearch("Go + HTTP", tw.TW_QUERY_TYPE_LATEST, "")
```

新客户端使用独立密钥，不修改全局地址。传入原始搜索词和游标，迁移时从空游标开始。搜索仅支持 Latest 和 Top。搜索和动态只在 `HasNextPage` 为真且 `NextCursor` 非空、未重复时才继续，并自行限制页数。原有 `GetUserFollwings` 返回类型不暴露下一页游标。

每次调用只请求一次，分页另计费，空结果也有最低费用。批量查询最多 100 个用户 ID，按不同 ID 分别查询和计费，结果可能缺项，按 ID 匹配。不要用 `CanDm` 或 `IsAutomated` 的占位值判断账号状态。

1inch
https://business.1inch.com/portal/dashboard

#infura
https://mainnet.infura.io 网址 https://developer.metamask.io/
# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

验收被拒后任务状态就坏了，请帮我修复。

站长对一个覆盖率只有 40% 的已提交任务点验收，接口正确报错“覆盖率低于阈值”，但任务状态却已经变成 accepted（accepted_at 还是空的）。之后巡护员补传剩余轨迹会被拒，站长再点验收也报非法状态流转，这个任务彻底卡死，只能人工改库。

期望：验收被拒时任务保持在 submitted、accepted_at 保持为空，巡护员可以继续补传轨迹，覆盖率达到 80% 后再次验收应当成功并记录验收时间。修复后请保证 go test -timeout=120s -count=1 ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t011-02
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t011-02.git
- parent SHA：f007dc835409e2cb8451398890fd205a77268dfb

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t011-02.git bug-repro
cd bug-repro
git checkout --detach f007dc835409e2cb8451398890fd205a77268dfb
go test ./internal/service -run "^TestRejectedAcceptanceLeavesTaskSubmitted$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestRejectedAcceptanceLeavesTaskSubmitted$" -count=1 -v
=== RUN   TestRejectedAcceptanceLeavesTaskSubmitted
    accept_rejection_state_test.go:50: after a refused acceptance status = accepted, want submitted
--- FAIL: TestRejectedAcceptanceLeavesTaskSubmitted (0.01s)
FAIL
FAIL	reserve-patrol/internal/service	0.053s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestRejectedAcceptanceLeavesTaskSubmitted$" -count=1 -v
=== RUN   TestRejectedAcceptanceLeavesTaskSubmitted
    accept_rejection_state_test.go:50: after a refused acceptance status = accepted, want submitted
--- FAIL: TestRejectedAcceptanceLeavesTaskSubmitted (0.00s)
FAIL
FAIL	reserve-patrol/internal/service	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./internal/service -run '^TestRejectedAcceptanceLeavesTaskSubmitted$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./...、go vet ./... 与 gofmt -l . 干净
验收被拒后状态仍为 submitted 且 accepted_at 为空；补传到 80% 后验收成功并写入 accepted_at；既有低覆盖率验收测试保持通过

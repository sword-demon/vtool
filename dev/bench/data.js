window.BENCHMARK_DATA = {
  "lastUpdate": 1797235161201,
  "repoUrl": "https://github.com/sword-demon/vtool",
  "entries": {
    "Benchmark": [
      {
        "commit": {
          "author": {
            "email": "1418667580@qq.com",
            "name": "王鑫123wangxin",
            "username": "sword-demon"
          },
          "committer": {
            "email": "1418667580@qq.com",
            "name": "王鑫123wangxin",
            "username": "sword-demon"
          },
          "distinct": true,
          "id": "47d8f31116c750d8259614fe9179b74b78ab18a7",
          "message": "test(ioc): add benchmarks for container registration and resolution\n\n- 覆盖注册、首次解析、单例/瞬态/接口解析与并发解析路径\n- 为 Benchmarks job 授予 contents: write，使 benchmark-action 能把结果推送到 gh-pages",
          "timestamp": "2026-12-14T14:59:55+08:00",
          "tree_id": "9f2676e6f5f6d589c15de4c7fd720a1562f7c131",
          "url": "https://github.com/sword-demon/vtool/commit/47d8f31116c750d8259614fe9179b74b78ab18a7"
        },
        "date": 1797231633774,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkProvide",
            "value": 223.5,
            "unit": "ns/op\t     400 B/op\t       5 allocs/op",
            "extra": "5283388 times\n4 procs"
          },
          {
            "name": "BenchmarkProvide - ns/op",
            "value": 223.5,
            "unit": "ns/op",
            "extra": "5283388 times\n4 procs"
          },
          {
            "name": "BenchmarkProvide - B/op",
            "value": 400,
            "unit": "B/op",
            "extra": "5283388 times\n4 procs"
          },
          {
            "name": "BenchmarkProvide - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "5283388 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs",
            "value": 271.9,
            "unit": "ns/op\t     400 B/op\t       5 allocs/op",
            "extra": "4395748 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs - ns/op",
            "value": 271.9,
            "unit": "ns/op",
            "extra": "4395748 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs - B/op",
            "value": 400,
            "unit": "B/op",
            "extra": "4395748 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "4395748 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve",
            "value": 1607,
            "unit": "ns/op\t     720 B/op\t      15 allocs/op",
            "extra": "680443 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve - ns/op",
            "value": 1607,
            "unit": "ns/op",
            "extra": "680443 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve - B/op",
            "value": 720,
            "unit": "B/op",
            "extra": "680443 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve - allocs/op",
            "value": 15,
            "unit": "allocs/op",
            "extra": "680443 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton",
            "value": 32.42,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "37172713 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton - ns/op",
            "value": 32.42,
            "unit": "ns/op",
            "extra": "37172713 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "37172713 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "37172713 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient",
            "value": 221,
            "unit": "ns/op\t      32 B/op\t       2 allocs/op",
            "extra": "5438089 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient - ns/op",
            "value": 221,
            "unit": "ns/op",
            "extra": "5438089 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient - B/op",
            "value": 32,
            "unit": "B/op",
            "extra": "5438089 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "5438089 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface",
            "value": 37.26,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "31511024 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface - ns/op",
            "value": 37.26,
            "unit": "ns/op",
            "extra": "31511024 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "31511024 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "31511024 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel",
            "value": 64.7,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "18286064 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel - ns/op",
            "value": 64.7,
            "unit": "ns/op",
            "extra": "18286064 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "18286064 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "18286064 times\n4 procs"
          }
        ]
      },
      {
        "commit": {
          "author": {
            "email": "1418667580@qq.com",
            "name": "王鑫123wangxin",
            "username": "sword-demon"
          },
          "committer": {
            "email": "1418667580@qq.com",
            "name": "王鑫123wangxin",
            "username": "sword-demon"
          },
          "distinct": true,
          "id": "4bec9c99f9bf99eabd91d36a6e842422e89a515a",
          "message": "docs: 更新 README 的用法、基准测试与 CI 说明\n\n- 补充环境要求、安装方式与 CI 徽章\n- IOC 段落加入用法示例、API 表、生命周期与错误语义\n- 新增基准测试说明与图表链接\n- 补充常用 make 目标、CI job 说明与目录结构\n- 修正 make test 命令与 Dependencies job 的描述",
          "timestamp": "2026-12-14T15:58:43+08:00",
          "tree_id": "c3e7d24c22775d348e35a8fa737d4ff58596df32",
          "url": "https://github.com/sword-demon/vtool/commit/4bec9c99f9bf99eabd91d36a6e842422e89a515a"
        },
        "date": 1797235160882,
        "tool": "go",
        "benches": [
          {
            "name": "BenchmarkProvide",
            "value": 164.8,
            "unit": "ns/op\t     400 B/op\t       5 allocs/op",
            "extra": "7108688 times\n4 procs"
          },
          {
            "name": "BenchmarkProvide - ns/op",
            "value": 164.8,
            "unit": "ns/op",
            "extra": "7108688 times\n4 procs"
          },
          {
            "name": "BenchmarkProvide - B/op",
            "value": 400,
            "unit": "B/op",
            "extra": "7108688 times\n4 procs"
          },
          {
            "name": "BenchmarkProvide - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "7108688 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs",
            "value": 191,
            "unit": "ns/op\t     400 B/op\t       5 allocs/op",
            "extra": "6236188 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs - ns/op",
            "value": 191,
            "unit": "ns/op",
            "extra": "6236188 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs - B/op",
            "value": 400,
            "unit": "B/op",
            "extra": "6236188 times\n4 procs"
          },
          {
            "name": "BenchmarkProvideAs - allocs/op",
            "value": 5,
            "unit": "allocs/op",
            "extra": "6236188 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve",
            "value": 1186,
            "unit": "ns/op\t     720 B/op\t      15 allocs/op",
            "extra": "916885 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve - ns/op",
            "value": 1186,
            "unit": "ns/op",
            "extra": "916885 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve - B/op",
            "value": 720,
            "unit": "B/op",
            "extra": "916885 times\n4 procs"
          },
          {
            "name": "BenchmarkFirstResolve - allocs/op",
            "value": 15,
            "unit": "allocs/op",
            "extra": "916885 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton",
            "value": 25.3,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "47683956 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton - ns/op",
            "value": 25.3,
            "unit": "ns/op",
            "extra": "47683956 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "47683956 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingleton - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "47683956 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient",
            "value": 169.9,
            "unit": "ns/op\t      32 B/op\t       2 allocs/op",
            "extra": "7094155 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient - ns/op",
            "value": 169.9,
            "unit": "ns/op",
            "extra": "7094155 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient - B/op",
            "value": 32,
            "unit": "B/op",
            "extra": "7094155 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveTransient - allocs/op",
            "value": 2,
            "unit": "allocs/op",
            "extra": "7094155 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface",
            "value": 28.78,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "41607580 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface - ns/op",
            "value": 28.78,
            "unit": "ns/op",
            "extra": "41607580 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "41607580 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveInterface - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "41607580 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel",
            "value": 48.39,
            "unit": "ns/op\t       0 B/op\t       0 allocs/op",
            "extra": "24272256 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel - ns/op",
            "value": 48.39,
            "unit": "ns/op",
            "extra": "24272256 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel - B/op",
            "value": 0,
            "unit": "B/op",
            "extra": "24272256 times\n4 procs"
          },
          {
            "name": "BenchmarkResolveSingletonParallel - allocs/op",
            "value": 0,
            "unit": "allocs/op",
            "extra": "24272256 times\n4 procs"
          }
        ]
      }
    ]
  }
}
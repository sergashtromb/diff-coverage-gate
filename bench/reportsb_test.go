package bench

import (
	"diff-coverage-gate/internal/report"
	"diff-coverage-gate/pkg/result"
	"testing"
)

func makeBenchConclusion() result.Conclusion {
	detail := result.NewLines()

	packages := []string{
		"pkg/service/user",
		"pkg/service/auth",
		"pkg/service/notification",
		"pkg/repository/user",
		"pkg/repository/order",
		"pkg/repository/product",
		"internal/handler/user",
		"internal/handler/auth",
		"internal/handler/order",
		"internal/handler/product",
		"internal/middleware/logging",
		"internal/middleware/auth",
		"internal/middleware/rate_limit",
		"internal/config/loader",
		"internal/config/validator",
		"internal/logger/file",
		"internal/logger/console",
		"internal/logger/formatter",
		"internal/cache/memory",
		"internal/cache/redis",
		"internal/cache/distributed",
		"internal/queue/rabbitmq",
		"internal/queue/kafka",
		"internal/queue/sqs",
		"internal/validator/email",
		"internal/validator/phone",
		"internal/validator/url",
		"internal/validator/uuid",
		"internal/validator/semver",
		"internal/serializer/json",
		"internal/serializer/xml",
		"internal/serializer/csv",
		"internal/formatter/html",
		"internal/formatter/markdown",
		"internal/formatter/text",
		"internal/signer/hmac",
		"internal/signer/jwt",
		"internal/signer/oauth",
		"internal/encryptor/aes",
		"internal/encryptor/rsa",
		"internal/encryptor/xor",
		"internal/parser/xml",
		"internal/parser/json",
		"internal/parser/yaml",
		"internal/parser/toml",
		"internal/parser/ini",
		"internal/client/http",
		"internal/client/grpc",
		"internal/client/rest",
		"internal/client/ws",
		"internal/client/sse",
		"internal/router/chi",
		"internal/router/gin",
		"internal/router/echo",
		"internal/router/negroni",
		"internal/router/mux",
		"internal/store/sql",
		"internal/store/nosql",
		"internal/store/graph",
		"internal/store/blob",
		"internal/store/keyvalue",
		"internal/event/broadcast",
		"internal/event/publish",
		"internal/event/subscribe",
		"internal/event/stream",
		"internal/event/sink",
		"internal/pipeline/stage1",
		"internal/pipeline/stage2",
		"internal/pipeline/stage3",
		"internal/pipeline/stage4",
		"internal/pipeline/stage5",
		"internal/scheduler/cron",
		"internal/scheduler/timer",
		"internal/scheduler/periodic",
		"internal/scheduler/delayed",
		"internal/scheduler/batch",
	}

	for _, pkg := range packages {
		for line := 1; line <= 50; line++ {
			if line%3 == 0 {
				detail.Add(pkg+"/"+pkg+".go", line, result.Covered)
			} else if line%3 == 1 {
				detail.Add(pkg+"/"+pkg+".go", line, result.Uncovered)
			} else {
				detail.Add(pkg+"/"+pkg+".go", line, result.NotInstrumented)
			}
		}
	}

	gStatus := detail.GetGlobalStatus()

	pkgPassed := make(map[string]bool, len(packages))
	for i, pkg := range packages {
		pkgPassed[pkg] = i%2 == 0
	}
	pkgPassed["internal/notchecked"] = false

	return result.Conclusion{
		GStatus:        gStatus,
		Passed:         true,
		PackagesPassed: pkgPassed,
	}
}

var skipped string

func BenchmarkMakeTextReport(b *testing.B) {
	conc := makeBenchConclusion()

	b.ResetTimer()
	startProfile(b)
	for i := 0; i < b.N; i++ {
		skipped = report.MakeTextReport(conc, 80)
	}
}

var jsonResult []byte

func BenchmarkMakeJSONReport(b *testing.B) {
	conc := makeBenchConclusion()

	b.ResetTimer()
	startProfile(b)
	for i := 0; i < b.N; i++ {
		jsonResult = report.MakeJSONReport(conc, 80)
	}
}

var mdSkipped string

func BenchmarkMakeMDReport(b *testing.B) {
	conc := makeBenchConclusion()

	packPercent := map[string]int{
		"pkg/service/user":               80,
		"pkg/service/auth":               75,
		"pkg/service/notification":       85,
		"pkg/repository/user":            80,
		"pkg/repository/order":           70,
		"pkg/repository/product":         90,
		"internal/handler/user":          80,
		"internal/handler/auth":          75,
		"internal/handler/order":         85,
		"internal/handler/product":       70,
		"internal/middleware/logging":    80,
		"internal/middleware/auth":       75,
		"internal/middleware/rate_limit": 85,
		"internal/config/loader":         80,
		"internal/config/validator":      70,
		"internal/logger/file":           80,
		"internal/logger/console":        75,
		"internal/logger/formatter":      85,
		"internal/cache/memory":          80,
		"internal/cache/redis":           70,
		"internal/cache/distributed":     90,
		"internal/queue/rabbitmq":        80,
		"internal/queue/kafka":           75,
		"internal/queue/sqs":             85,
		"internal/validator/email":       80,
		"internal/validator/phone":       70,
		"internal/validator/url":         75,
		"internal/validator/uuid":        85,
		"internal/validator/semver":      80,
		"internal/serializer/json":       80,
		"internal/serializer/xml":        75,
		"internal/serializer/csv":        85,
		"internal/formatter/html":        80,
		"internal/formatter/markdown":    70,
		"internal/formatter/text":        75,
		"internal/signer/hmac":           90,
		"internal/signer/jwt":            85,
		"internal/signer/oauth":          80,
		"internal/encryptor/aes":         95,
		"internal/encryptor/rsa":         90,
		"internal/encryptor/xor":         80,
		"internal/parser/xml":            80,
		"internal/parser/json":           75,
		"internal/parser/yaml":           85,
		"internal/parser/toml":           70,
		"internal/parser/ini":            75,
		"internal/client/http":           80,
		"internal/client/grpc":           85,
		"internal/client/rest":           75,
		"internal/client/ws":             80,
		"internal/client/sse":            70,
		"internal/router/chi":            80,
		"internal/router/gin":            85,
		"internal/router/echo":           75,
		"internal/router/negroni":        80,
		"internal/router/mux":            70,
		"internal/store/sql":             85,
		"internal/store/nosql":           75,
		"internal/store/graph":           80,
		"internal/store/blob":            70,
		"internal/store/keyvalue":        75,
		"internal/event/broadcast":       80,
		"internal/event/publish":         85,
		"internal/event/subscribe":       75,
		"internal/event/stream":          80,
		"internal/event/sink":            70,
		"internal/pipeline/stage1":       80,
		"internal/pipeline/stage2":       85,
		"internal/pipeline/stage3":       75,
		"internal/pipeline/stage4":       80,
		"internal/pipeline/stage5":       70,
		"internal/scheduler/cron":        80,
		"internal/scheduler/timer":       75,
		"internal/scheduler/periodic":    85,
		"internal/scheduler/delayed":     80,
		"internal/scheduler/batch":       70,
	}

	b.ResetTimer()
	startProfile(b)
	for i := 0; i < b.N; i++ {
		mdSkipped = report.MakeMDReport(conc, 80, packPercent)
	}
}

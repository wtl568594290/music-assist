package appmeta

// 构建时由 -ldflags -X 注入
//
//	-X musicassist/internal/appmeta.appName=<APP_NAME>
//	-X musicassist/internal/appmeta.r2PublicBaseUrl=<R2_PUBLIC_BASE_URL>
var (
	appName         string
	r2PublicBaseUrl string
)

func AppName() string {
	if appName == "" {
		return ProjectName
	}
	return appName
}

func R2PublicBaseURL() string {
	return r2PublicBaseUrl
}

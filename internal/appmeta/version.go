package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.28"
	UpstreamECSVersion = "v0.2.35"
)

func ReleaseVersion() string {
	return "v" + Version
}

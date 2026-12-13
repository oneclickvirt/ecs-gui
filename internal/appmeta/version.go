package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.35"
	UpstreamECSVersion = "v0.2.40"
)

func ReleaseVersion() string {
	return "v" + Version
}

package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.40"
	UpstreamECSVersion = "v0.2.46"
)

func ReleaseVersion() string {
	return "v" + Version
}

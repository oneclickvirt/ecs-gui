package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.39"
	UpstreamECSVersion = "v0.2.45"
)

func ReleaseVersion() string {
	return "v" + Version
}

package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.34"
	UpstreamECSVersion = "v0.2.39"
)

func ReleaseVersion() string {
	return "v" + Version
}

package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.26"
	UpstreamECSVersion = "v0.2.33"
)

func ReleaseVersion() string {
	return "v" + Version
}

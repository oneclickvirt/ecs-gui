package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.41"
	UpstreamECSVersion = "v0.2.47"
)

func ReleaseVersion() string {
	return "v" + Version
}

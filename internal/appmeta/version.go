package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.36"
	UpstreamECSVersion = "v0.2.41"
)

func ReleaseVersion() string {
	return "v" + Version
}

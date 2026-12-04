package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.29"
	UpstreamECSVersion = "v0.2.36"
)

func ReleaseVersion() string {
	return "v" + Version
}

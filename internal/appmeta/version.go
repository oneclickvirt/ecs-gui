package appmeta

var (
	AppID              = "com.oneclickvirt.goecs"
	AppName            = "goecs"
	Version            = "0.2.38"
	UpstreamECSVersion = "v0.2.44"
)

func ReleaseVersion() string {
	return "v" + Version
}

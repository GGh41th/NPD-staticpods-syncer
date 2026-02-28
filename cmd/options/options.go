package options

import "github.com/spf13/pflag"

type StaticPodsSyncerOptions struct {
	KubeConfig    string
	StaticPodsDir string
}

func (options *StaticPodsSyncerOptions) ParseFlags(fs *pflag.FlagSet) {
	fs.StringVar(&options.KubeConfig, "kubeConfig", "/etc/kubernetes/admin.conf", "KubeConfig Path")
	fs.StringVar(&options.StaticPodsDir, "staticPodsDir", "/etc/kubernetes/manifests", "Path for static pods manifests directory")
}

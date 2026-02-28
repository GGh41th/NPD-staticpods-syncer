package cmd

import (
	"context"
	"fmt"
	"os"
	"path"

	"github.com/ggh41th/npd-static-pods/cmd/options"
	"github.com/ggh41th/npd-static-pods/pkg/types"
	"github.com/ggh41th/npd-static-pods/pkg/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func NewStaticPodSyncerCommand() *cobra.Command {
	opts := new(options.StaticPodsSyncerOptions)
	fs := pflag.NewFlagSet("PodSyncer", pflag.ExitOnError)
	opts.ParseFlags(fs)

	cmd := &cobra.Command{
		Use:   "staic-pods-syncer [flags]",
		Short: "Ensures that static pods are present in the API Server",
		Run: func(cmd *cobra.Command, args []string) {
			if err := fs.Parse(args); err != nil {
				os.Exit(int(types.Unkown))
			}
			checkSyncedStaticPods(opts)
		},
	}
	cmd.Flags().AddFlagSet(fs)
	return cmd

}

func checkSyncedStaticPods(opts *options.StaticPodsSyncerOptions) {

	// The Pod names will be suffixed with the node hostname with a
	// leading hyphen.
	hostName, err := os.Hostname()
	if err != nil {
		os.Exit(int(types.Unkown))
	}

	restConfig, err := clientcmd.BuildConfigFromFlags("", opts.KubeConfig)
	if err != nil {
		fmt.Println(err)
		os.Exit(int(types.Unkown))
	}

	kubeClient, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		fmt.Println(err)
		os.Exit(int(types.Unkown))
	}

	if _, err := os.Stat(opts.StaticPodsDir); err != nil {
		// Manifests directory does not exist.
		fmt.Print(err)
		os.Exit(int(types.Unkown))
	}

	files, err := os.ReadDir(opts.StaticPodsDir)

	if err != nil {
		fmt.Print(err)
		os.Exit(int(types.Unkown))
	}

	for _, f := range files {

		// Kubelet ignores hidden files.
		if !f.IsDir() || !(f.Name()[0] == '.') {

			data, err := os.ReadFile(path.Join(opts.StaticPodsDir, f.Name()))
			if err != nil {
				fmt.Print(err)
				os.Exit(int(types.Unkown))
			}

			isPod, p := utils.ExtractPod(f.Name(), data)
			// Note that this implementation is flawed ,  since a manifest could be
			// invalid (e.g: Kubectl apply will complain) , in that case we shouldn't
			// check for a mirror pod in the Api Server.

			//TODO(GGh41th): Find the simplest way to fix that
			if isPod {
				pn := p.Name + "-" + hostName
				if _, err := kubeClient.CoreV1().Pods(p.Namespace).Get(context.Background(), pn, metav1.GetOptions{}); err != nil {
					if apierrors.IsNotFound(err) {
						fmt.Printf("MirrorPod for pod:%s in ns:%s was not found", pn, p.Namespace)
						os.Exit(int(types.NonOk))
					}
					fmt.Print(err)
					os.Exit(int(types.Unkown))
				}
			}
		}
	}
	os.Exit(int(types.Ok))
}

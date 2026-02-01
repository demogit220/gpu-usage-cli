/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/demogit220/gpu-usage-cli/internal"
	"github.com/spf13/cobra"
)

// usageCmd represents the usage command
var usageCmd = &cobra.Command{
	Use:   "usage",
	Short: "Shows usage of the GPU(s)",
	RunE: func(cmd *cobra.Command, args []string) error {
		jsonOut, _ := cmd.Flags().GetBool("json")
		watchInterval, _ := cmd.Flags().GetDuration("watch")
		count, _ := cmd.Flags().GetInt("count")
		gpuIndex, _ := cmd.Flags().GetInt("gpu")

		if _, err := exec.LookPath("nvidia-smi"); err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "nvidia-smi not found, GPU checks are unavailable on this host")
			return nil
		}

		runOnce := func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			nvCmd := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=utilization.gpu,memory.used", "--format=csv,noheader,nounits")
			output, err := nvCmd.Output()
			if err != nil {
				if ctx.Err() == context.DeadlineExceeded {
					return errors.New("nvidia-smi timed out")
				}
				return fmt.Errorf("error running nvidia-smi: %w", err)
			}

			stats, err := internal.ParseNvidiaSMIOutput(string(output))
			if err != nil {
				return fmt.Errorf("parsing nvidia-smi output: %w", err)
			}

			// filter by gpu index if requested
			if gpuIndex >= 0 {
				filtered := make([]internal.GPUStat, 0, len(stats))
				for _, s := range stats {
					if s.Index == gpuIndex {
						filtered = append(filtered, s)
					}
				}
				stats = filtered
			}

			if jsonOut {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				if err := enc.Encode(stats); err != nil {
					return fmt.Errorf("json encode: %w", err)
				}
				return nil
			}

			for _, s := range stats {
				fmt.Fprintf(cmd.OutOrStdout(), "GPU %d: Utilization: %d%% | VRAM Used: %d MB\n", s.Index, s.Util, s.MemMB)
			}
			return nil
		}

		if watchInterval > 0 {
			if count <= 0 {
				// infinite watch
				ticker := time.NewTicker(watchInterval)
				defer ticker.Stop()
				for {
					if err := runOnce(); err != nil {
						fmt.Fprintln(cmd.ErrOrStderr(), err)
					}
					<-ticker.C
				}
			}

			for i := 0; i < count; i++ {
				if err := runOnce(); err != nil {
					return err
				}
				if i < count-1 {
					time.Sleep(watchInterval)
				}
			}
			return nil
		}

		return runOnce()
	},
}

func init() {
	usageCmd.Flags().BoolP("json", "j", false, "Output as JSON")
	usageCmd.Flags().DurationP("watch", "w", 0, "Watch interval (e.g. 2s). When set, runs repeatedly")
	usageCmd.Flags().IntP("count", "c", 1, "Number of samples to take when watching (0 = infinite)")
	usageCmd.Flags().IntP("gpu", "g", -1, "GPU index to show (default: all)")
	rootCmd.AddCommand(usageCmd)
}

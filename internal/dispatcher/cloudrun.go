package dispatcher

import (
	"context"
	"fmt"
	"time"

	run "cloud.google.com/go/run/apiv2"
	"cloud.google.com/go/run/apiv2/runpb"
	"google.golang.org/api/option"
)

func NewCloudRunJobsClient(ctx context.Context, local bool, endpoint string) (*run.JobsClient, error) {
	if local {
		return run.NewJobsRESTClient(ctx, option.WithEndpoint(endpoint), option.WithoutAuthentication())
	}
	return run.NewJobsRESTClient(ctx)
}

/* Returns operation name, resource name, error */
func RunCloudRunJob(ctx context.Context, client *run.JobsClient, project, region, job string) (string, string, error) {
	resourceName := fmt.Sprintf("projects/%s/locations/%s/jobs/%s", project, region, job)

	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	op, err := client.RunJob(callCtx, &runpb.RunJobRequest{
		Name: resourceName,
	})
	if err != nil {
		return "", resourceName, err
	}

	return op.Name(), resourceName, nil
}

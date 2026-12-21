package runner

import (
	"context"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/tosin2013/chalkeus/internal/k8s"
)

func pendingPod(msg string) *corev1.Pod {
	return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "grade-1-x", Namespace: "pilot-g", Labels: map[string]string{"job-name": "grade-1"}},
		Status: corev1.PodStatus{Phase: corev1.PodPending, Conditions: []corev1.PodCondition{{
			Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: corev1.PodReasonUnschedulable, Message: msg}}}}
}

// 030 T028: a pod unschedulable for lack of CPU past the wait limit → Unschedulable; one scheduled
// before it → the job's own outcome.
func TestWaitUnschedulable(t *testing.T) {
	oldW, oldP := k8s.UnschedulableWait, k8s.WaitPoll
	k8s.UnschedulableWait, k8s.WaitPoll = 150*time.Millisecond, 10*time.Millisecond
	defer func() { k8s.UnschedulableWait, k8s.WaitPoll = oldW, oldP }()
	job := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: "grade-1", Namespace: "pilot-g"}}
	h := Handle{Kind: "grader", Namespace: "pilot-g", Name: "grade-1"}

	msg := "0/1 nodes are available: 1 Insufficient cpu."
	cs := fake.NewSimpleClientset(job.DeepCopy(), pendingPod(msg))
	j := Jobs{C: &k8s.Client{CS: cs}}
	if got := j.Wait(h, 5*time.Second); got != Unschedulable {
		t.Fatalf("stuck pod: %s", got)
	}
	if ok, got := j.C.PodUnschedulable(h.Namespace, h.Name); !ok || got != msg { // what Status records
		t.Fatalf("reason: %v %q", ok, got)
	}

	// Another reason (an image pull, a taint) is not a capacity stop.
	cs = fake.NewSimpleClientset(job.DeepCopy(), pendingPod("0/1 nodes are available: 1 node(s) had untolerated taint."))
	if got := (Jobs{C: &k8s.Client{CS: cs}}).Wait(h, 400*time.Millisecond); got != "Timeout" {
		t.Fatalf("taint: %s", got)
	}

	// Scheduled before the limit, then complete.
	cs = fake.NewSimpleClientset(job.DeepCopy(), pendingPod(msg))
	go func() {
		time.Sleep(60 * time.Millisecond)
		p := pendingPod("")
		p.Status = corev1.PodStatus{Phase: corev1.PodRunning, Conditions: []corev1.PodCondition{{Type: corev1.PodScheduled, Status: corev1.ConditionTrue}}}
		_, _ = cs.CoreV1().Pods("pilot-g").UpdateStatus(context.Background(), p, metav1.UpdateOptions{})
		time.Sleep(200 * time.Millisecond)
		done := job.DeepCopy()
		done.Status.Conditions = []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}}
		_, _ = cs.BatchV1().Jobs("pilot-g").UpdateStatus(context.Background(), done, metav1.UpdateOptions{})
	}()
	if got := (Jobs{C: &k8s.Client{CS: cs}}).Wait(h, 5*time.Second); got != "Complete" {
		t.Fatalf("scheduled late: %s", got)
	}
}

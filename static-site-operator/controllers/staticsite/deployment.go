package staticsite

import (
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1 "static-site-operator/api/v1"
)

const (
	revisionAnnotation = "web.acme.io/revision"
	cloneImage         = "alpine/git"
	serveImage         = "nginxinc/nginx-unprivileged:alpine"
	servePort          = 8080
	progressDeadline   = 300
	cloneName          = "clone"
	sourcePath         = "/src"
	sitePath           = "/site"
	htmlPath           = "/usr/share/nginx/html"
)

func deployment(site *v1.StaticSite, commit string) *appsv1.Deployment {
	matchLabels := labels(site)

	return &appsv1.Deployment{
		Name:      site.Name,
		Namespace: site.Namespace,
		Labels:    matchLabels,
		Spec: appsv1.DeploymentSpec{
			Replicas:                new(site.Spec.Replicas),
			ProgressDeadlineSeconds: new(int32(progressDeadline)),
			Selector:                &metav1.LabelSelector{MatchLabels: matchLabels},
			Strategy: appsv1.DeploymentStrategy{
				Type: appsv1.RollingUpdateDeploymentStrategyType,
				RollingUpdate: &appsv1.RollingUpdateDeployment{
					MaxUnavailable: new(intstr.FromInt32(0)),
					MaxSurge:       new(intstr.FromInt32(1)),
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      matchLabels,
					Annotations: map[string]string{revisionAnnotation: site.Status.Revision},
				},
				Spec: corev1.PodSpec{
					InitContainers: []corev1.Container{clone(site, commit), build(site)},
					Containers:     []corev1.Container{nginx()},
					Volumes: []corev1.Volume{
						{Name: "src", EmptyDir: &corev1.EmptyDirVolumeSource{}},
						{Name: "site", EmptyDir: &corev1.EmptyDirVolumeSource{}},
					},
				},
			},
		},
	}
}

func clone(site *v1.StaticSite, commit string) corev1.Container {
	script := strings.Join([]string{
		"set -e",
		"git init -q " + sourcePath,
		"cd " + sourcePath,
		`git fetch -q --depth 1 "$REPOSITORY" "$COMMIT"`,
		"git checkout -q FETCH_HEAD",
		"rm -rf .git",
	}, "\n")

	return corev1.Container{
		Name:    cloneName,
		Image:   cloneImage,
		Command: []string{"sh", "-c", script},
		Env: []corev1.EnvVar{
			{Name: "REPOSITORY", Value: site.Spec.Repository},
			{Name: "COMMIT", Value: commit},
		},
		VolumeMounts: []corev1.VolumeMount{{Name: "src", MountPath: sourcePath}},
	}
}

func build(site *v1.StaticSite) corev1.Container {
	steps := append([]string{"set -e"}, site.Spec.Build.Commands...)
	steps = append(steps, fmt.Sprintf("cp -R %s/. %s/", shellQuote(site.Spec.Build.Output), sitePath))

	return corev1.Container{
		Name:       "build",
		Image:      site.Spec.Build.Image,
		Command:    []string{"sh", "-c", strings.Join(steps, "\n")},
		WorkingDir: sourcePath,
		VolumeMounts: []corev1.VolumeMount{
			{Name: "src", MountPath: sourcePath},
			{Name: "site", MountPath: sitePath},
		},
	}
}

func nginx() corev1.Container {
	return corev1.Container{
		Name:         "nginx",
		Image:        serveImage,
		Ports:        []corev1.ContainerPort{{Name: "http", ContainerPort: servePort}},
		VolumeMounts: []corev1.VolumeMount{{Name: "site", MountPath: htmlPath, ReadOnly: true}},
		ReadinessProbe: &corev1.Probe{
			HTTPGet:       &corev1.HTTPGetAction{Path: "/", Port: intstr.FromInt32(servePort)},
			PeriodSeconds: 5,
		},
	}
}

func servedCommit(d *appsv1.Deployment, repository string) string {
	if d == nil || len(d.Spec.Template.Spec.InitContainers) == 0 {
		return ""
	}
	first := d.Spec.Template.Spec.InitContainers[0]
	if first.Name != cloneName {
		return ""
	}
	env := map[string]string{}
	for _, e := range first.Env {
		env[e.Name] = e.Value
	}
	if env["REPOSITORY"] != repository {
		return ""
	}

	return env["COMMIT"]
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func labels(site *v1.StaticSite) map[string]string {
	return map[string]string{"app": site.Name}
}

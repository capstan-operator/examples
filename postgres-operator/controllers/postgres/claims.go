package postgres

import (
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/capstan"

	v1 "postgres-operator/api/v1"
)

func grownClaims(r *operator.Request, pg *v1.Postgres) ([]client.Object, error) {
	claims, err := r.List[corev1.PersistentVolumeClaim](operator.Labels(pg))
	if err != nil {
		return nil, err
	}

	var grown []client.Object
	for _, claim := range claims {
		if !needsToGrow(pg, claim) {
			continue
		}
		grown = append(grown, &corev1.PersistentVolumeClaim{
			Name:      claim.Name,
			Namespace: claim.Namespace,
			Spec: corev1.PersistentVolumeClaimSpec{
				Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: pg.Spec.Storage}},
			},
		})
	}

	return grown, nil
}

func needsToGrow(pg *v1.Postgres, claim *corev1.PersistentVolumeClaim) bool {
	current := claim.Spec.Resources.Requests[corev1.ResourceStorage]

	return isDataClaimOf(pg, claim.Name) && claim.Status.Phase == corev1.ClaimBound && pg.Spec.Storage.Cmp(current) > 0
}

func isDataClaimOf(pg *v1.Postgres, claim string) bool {
	ordinal, ok := strings.CutPrefix(claim, "data-"+pg.Name+"-")
	if !ok {
		return false
	}
	_, err := strconv.Atoi(ordinal)

	return err == nil
}

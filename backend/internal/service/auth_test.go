package service

import (
	"testing"

	"backend/internal/model"
)

func TestRoleGroupsResolve(t *testing.T) {
	groups := RoleGroups{Admin: "/Admins", Teacher: "/Teachers", Student: "/Students"}
	tests := []struct {
		name       string
		membership []string
		want       model.Role
	}{
		{"student subgroup", []string{"/Students/Group A"}, model.RoleStudent},
		{"teacher above student", []string{"/Students", "/Teachers"}, model.RoleTeacher},
		{"admin above staff", []string{"/Teachers", "/Admins"}, model.RoleAdmin},
		{"similar name has no role", []string{"/Admins-trainees", "/Other/Students"}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := groups.resolve(test.membership); got != test.want {
				t.Errorf("role = %q, want %q", got, test.want)
			}
		})
	}
}

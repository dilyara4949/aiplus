package model

import "testing"

func TestValidPhone(t *testing.T) {
	type test struct {
		name      string
		phone     string
		expectErr bool
	}

	tests := []test{
		{
			name:      "Valid8",
			phone:     "89001234567", // 8 + 10
			expectErr: false,
		},
		{
			name:      "Valid+7",
			phone:     "+79001234567", // +7 + 10
			expectErr: false,
		},

		{
			name:      "Invalid_Short",
			phone:     "8900123456", // 8 + 9
			expectErr: true,
		},
		{
			name:      "Invalid_Long",
			phone:     "890012345678", // 8 + 11
			expectErr: true,
		},
		{
			name:      "Invalid_MissingPrefix",
			phone:     "9001234567",
			expectErr: true,
		},
		{
			name:      "Invalid_WrongPrefix",
			phone:     "79001234567", // missing '+'
			expectErr: true,
		},
		{
			name:      "Invalid_Phone",
			phone:     "+19001234567",
			expectErr: true,
		},
		{
			name:      "Invalid_Empty",
			phone:     "",
			expectErr: true,
		},

		{
			name:      "Invalid_NotDigit",
			phone:     "8900123456a",
			expectErr: true,
		},
		{
			name:      "Invalid_Spaces",
			phone:     "8 900 123 45 67",
			expectErr: true,
		},
		{
			name:      "Invalid_DoublePlus",
			phone:     "++79001234567",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidPhone(tt.phone)

			if tt.expectErr {
				if err == nil {
					t.Errorf("ValidPhone(%s) expected an error, but got nil", tt.phone)
				}
			} else {
				if err != nil {
					t.Errorf("ValidPhone(%s) did not expect an error, but got: %v", tt.phone, err)
				}
			}
		})
	}
}

func TestValidate(t *testing.T) {
	type testCase struct {
		name      string
		request   CreateEmployeeRequest
		expectErr bool
		errMsg    string
	}

	tests := []testCase{
		{
			name: "Valid",
			request: CreateEmployeeRequest{
				FirstName:  "1",
				LastName:   "1",
				MiddleName: "1",
				City:       "1",
				Phone:      "87007007070",
			},
			expectErr: false,
		},
		{
			name: "Invalid_NoFirstName",
			request: CreateEmployeeRequest{
				LastName:   "1",
				MiddleName: "1",
				City:       "1",
				Phone:      "89123456789",
			},
			expectErr: true,
			errMsg:    "required fields are missing",
		},
		{
			name: "Invalid_NoPhone",
			request: CreateEmployeeRequest{
				FirstName:  "1",
				LastName:   "1",
				MiddleName: "1",
				City:       "1",
				Phone:      "",
			},
			expectErr: true,
			errMsg:    "required fields are missing",
		},
		{
			name: "Invalid_NoMiddleName",
			request: CreateEmployeeRequest{
				FirstName: "1",
				LastName:  "1",
				City:      "1",
				Phone:     "+79123456789",
			},
			expectErr: true,
			errMsg:    "required fields are missing",
		},
		{
			name: "Failure_InvalidPhoneFormat",
			request: CreateEmployeeRequest{
				FirstName:  "1",
				LastName:   "1",
				MiddleName: "1",
				City:       "1",
				Phone:      "12345667",
			},
			expectErr: true,
			errMsg:    "invalid phone format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()

			if tt.expectErr {
				if err == nil {
					t.Errorf("Validate() expected an error with message '%s', but got nil", tt.errMsg)
				} else if err.Error() != tt.errMsg && tt.errMsg != "" {
					t.Errorf("Validate() error message mismatch. Expected: '%s', Got: '%v'", tt.errMsg, err)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() did not expect an error, but got: %v", err)
				}
			}
		})
	}
}

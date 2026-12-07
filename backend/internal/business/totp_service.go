package business

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/models"
	"github.com/skip2/go-qrcode"
)

const (
	totpChallengeTTL = 5 * time.Minute
	totpStepSeconds  = 30
	totpAttemptLimit = 5
)

var (
	ErrTOTPUnavailable = errors.New("TOTP belum dikonfigurasi")
	ErrTOTPChallenge   = errors.New("Verifikasi sudah berakhir. Masuk kembali dengan password.")
	ErrTOTPCode        = errors.New("Kode verifikasi tidak valid atau sudah digunakan.")
	ErrTOTPPassword    = errors.New("Password saat ini salah.")
	ErrTOTPAdminPolicy = errors.New("TOTP wajib untuk akun ini. Hubungi administrator untuk mengubah kebijakan.")
	ErrTOTPLimit       = errors.New("Terlalu banyak percobaan. Coba lagi setelah lima menit.")
)

type totpRepository interface {
	ChallengeUserID(context.Context, string) (int64, error)
	WithState(context.Context, int64, string, func(*models.TOTPState) error) error
	Users(context.Context) ([]models.TOTPUser, error)
	Status(context.Context, int64) (models.TOTPStatus, error)
	SetPolicy(context.Context, int64, bool) error
}

type TOTPService struct {
	repo   totpRepository
	cipher cipher.AEAD
	issuer string
}

// Secret disimpan dengan AES-GCM dan diikat ke ID akun sebagai data autentikasi tambahan.
func NewTOTPService(repo totpRepository, key, issuer string) (*TOTPService, error) {
	s := &TOTPService{repo: repo, issuer: issuer}
	if issuer == "" {
		s.issuer = "KevInside"
	}
	if key == "" {
		return s, nil
	}
	raw, err := hex.DecodeString(key)
	if err != nil || len(raw) != 32 {
		return nil, errors.New("TOTP_ENCRYPTION_KEY harus 32 byte dalam format hex")
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, err
	}
	s.cipher, err = cipher.NewGCMWithRandomNonce(block)
	return s, err
}

func (s *TOTPService) Users(ctx context.Context) ([]models.TOTPUser, error) { return s.repo.Users(ctx) }

func (s *TOTPService) SetPolicy(ctx context.Context, id int64, required bool) error {
	if required && s.cipher == nil {
		return ErrTOTPUnavailable
	}
	return s.repo.SetPolicy(ctx, id, required)
}

func randomHex(size int) (string, error) {
	raw := make([]byte, size)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func totpDigest(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

func totpCode(secret []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	// SHA-1 adalah parameter interoperabilitas HMAC-TOTP yang digunakan aplikasi Authenticator.
	mac := hmac.New(sha1.New, secret)
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 15
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1_000_000)
}

func matchedTOTPStep(secret []byte, now time.Time, code string, lastStep int64) (int64, bool) {
	step := now.Unix() / totpStepSeconds
	// Toleransi satu interval menangani sedikit pergeseran jam. Step yang sudah dipakai ditolak.
	for _, candidate := range []int64{step, step - 1, step + 1} {
		if candidate > lastStep && subtle.ConstantTimeCompare([]byte(code), []byte(totpCode(secret, candidate))) == 1 {
			return candidate, true
		}
	}
	return 0, false
}

func (s *TOTPService) Begin(ctx context.Context, c models.UserCredentials) (*models.TOTPChallenge, error) {
	if s.cipher == nil {
		return nil, ErrTOTPUnavailable
	}
	token, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	challenge := &models.TOTPChallenge{Token: token}
	now := time.Now().UTC()
	err = s.repo.WithState(ctx, c.User.UserID, c.PasswordHash, func(state *models.TOTPState) error {
		if !state.Required || state.Revision != c.User.TOTPRevision {
			return ErrTOTPChallenge
		}
		if state.AttemptStarted != nil && now.Before(state.AttemptStarted.Add(totpChallengeTTL)) && state.Attempts >= totpAttemptLimit {
			return ErrTOTPLimit
		}
		account := []byte(strconv.FormatInt(c.User.UserID, 10))
		// Gunakan seed yang sama saat QR dibuka ulang. Setup baru hanya terjadi sesudah policy direset.
		if len(state.Ciphertext) == 0 {
			secret := make([]byte, 20)
			if _, err := rand.Read(secret); err != nil {
				return err
			}
			state.Ciphertext = s.cipher.Seal(nil, nil, secret, account)
		}
		if !state.Confirmed {
			secret, err := s.cipher.Open(nil, nil, state.Ciphertext, account)
			if err != nil {
				return err
			}
			challenge.Setup = true
			challenge.SetupKey = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret)
			label := s.issuer + ":" + c.User.Username
			params := url.Values{"secret": {challenge.SetupKey}, "issuer": {s.issuer}, "digits": {"6"}, "period": {"30"}, "algorithm": {"SHA1"}}
			uri := "otpauth://totp/" + url.PathEscape(label) + "?" + params.Encode()
			png, err := qrcode.Encode(uri, qrcode.Medium, 256)
			if err != nil {
				return err
			}
			challenge.QRCodePNG = base64.StdEncoding.EncodeToString(png)
		}
		hash, expires := totpDigest(token), now.Add(totpChallengeTTL)
		state.ChallengeHash, state.ChallengeExpires = &hash, &expires
		return nil
	})
	if err != nil {
		return nil, err
	}
	return challenge, nil
}

func (s *TOTPService) ChallengeUserID(ctx context.Context, token string) (int64, error) {
	if len(token) != 64 {
		return 0, ErrTOTPChallenge
	}
	id, err := s.repo.ChallengeUserID(ctx, totpDigest(token))
	if errors.Is(err, models.ErrUserNotFound) {
		return 0, ErrTOTPChallenge
	}
	return id, err
}

func (s *TOTPService) Verify(ctx context.Context, c models.UserCredentials, token, code string) ([]string, error) {
	if s.cipher == nil {
		return nil, ErrTOTPUnavailable
	}
	now := time.Now().UTC()
	hash := totpDigest(token)
	var recovery []string
	var invalid error
	err := s.repo.WithState(ctx, c.User.UserID, c.PasswordHash, func(state *models.TOTPState) error {
		if !state.Required || state.Revision != c.User.TOTPRevision || state.ChallengeHash == nil ||
			*state.ChallengeHash != hash || state.ChallengeExpires == nil || !now.Before(*state.ChallengeExpires) {
			return ErrTOTPChallenge
		}
		if err := s.checkCode(state, c.User.UserID, now, code); err != nil {
			if errors.Is(err, ErrTOTPCode) || errors.Is(err, ErrTOTPLimit) {
				invalid = err
				return nil // Komit perubahan penghitung sebelum mengirim penolakan.
			}
			return err
		}
		if !state.Confirmed {
			for i := 0; i < 8; i++ {
				value, err := randomHex(12)
				if err != nil {
					return err
				}
				state.RecoveryHashes = append(state.RecoveryHashes, totpDigest(value))
				recovery = append(recovery, value)
			}
			state.Confirmed = true
		}
		state.ChallengeHash, state.ChallengeExpires, state.AttemptStarted, state.Attempts = nil, nil, nil, 0
		return nil
	})
	if err != nil {
		return nil, err
	}
	return recovery, invalid
}

func (s *TOTPService) checkCode(state *models.TOTPState, userID int64, now time.Time, code string) error {
	if s.cipher == nil {
		return ErrTOTPUnavailable
	}
	if state.AttemptStarted == nil || !now.Before(state.AttemptStarted.Add(totpChallengeTTL)) {
		state.AttemptStarted, state.Attempts = &now, 0
	}
	if state.Attempts >= totpAttemptLimit {
		return ErrTOTPLimit
	}

	secret, err := s.cipher.Open(nil, nil, state.Ciphertext, []byte(strconv.FormatInt(userID, 10)))
	if err != nil {
		return err
	}
	if step, valid := matchedTOTPStep(secret, now, code, state.LastStep); valid {
		state.LastStep = step
		return nil
	}
	if state.Confirmed && len(code) == 24 {
		digest := totpDigest(strings.ToLower(code))
		for index, stored := range state.RecoveryHashes {
			if subtle.ConstantTimeCompare([]byte(stored), []byte(digest)) == 1 {
				state.RecoveryHashes = append(state.RecoveryHashes[:index], state.RecoveryHashes[index+1:]...)
				return nil
			}
		}
	}
	state.Attempts++
	if state.Attempts >= totpAttemptLimit {
		return ErrTOTPLimit
	}
	return ErrTOTPCode
}

func (s *TOTPService) Status(ctx context.Context, id int64) (models.TOTPStatus, error) {
	return s.repo.Status(ctx, id)
}

// Pengguna bisa mengatur faktor miliknya. Kebijakan admin hanya dapat dilonggarkan oleh administrator.
func (s *TOTPService) SetSelfPolicy(ctx context.Context, c models.UserCredentials, required bool, code string) (bool, error) {
	if required && s.cipher == nil {
		return false, ErrTOTPUnavailable
	}
	var changed bool
	var validationErr error
	err := s.repo.WithState(ctx, c.User.UserID, c.PasswordHash, func(state *models.TOTPState) error {
		if state.Required == required {
			return nil
		}
		if !required && state.AdminRequired && c.User.Role.RoleName != "admin" {
			return ErrTOTPAdminPolicy
		}
		if !required && state.Confirmed {
			if err := s.checkCode(state, c.User.UserID, time.Now().UTC(), code); err != nil {
				if errors.Is(err, ErrTOTPCode) || errors.Is(err, ErrTOTPLimit) {
					validationErr = err
					return nil
				}
				return err
			}
		}
		state.Required = required
		if !required {
			state.AdminRequired = false
		}
		changed = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return changed, validationErr
}

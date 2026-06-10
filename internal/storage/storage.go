package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.etcd.io/bbolt"
	"policycli/internal/config"
	"policycli/internal/crypto"
	"policycli/internal/models"
)

var (
	bucketPolicies     = []byte("policies")
	bucketEndorsements = []byte("endorsements")
	bucketClaims       = []byte("claims")
	bucketNCDRecords   = []byte("ncd_records")
	bucketReminders    = []byte("reminders")
	bucketMeta         = []byte("meta")
)

type Store struct {
	db  *bbolt.DB
	key string
}

func NewStore(cfg *config.Config) (*Store, error) {
	dbDir := filepath.Dir(cfg.DBPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.ArchiveDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.JSONDataDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.LogDir, 0755); err != nil {
		return nil, err
	}

	db, err := bbolt.Open(cfg.DBPath, 0600, &bbolt.Options{Timeout: 10 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	err = db.Update(func(tx *bbolt.Tx) error {
		for _, b := range [][]byte{bucketPolicies, bucketEndorsements, bucketClaims, bucketNCDRecords, bucketReminders, bucketMeta} {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create buckets: %w", err)
	}

	return &Store{db: db, key: cfg.DBKey}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) encryptVal(v interface{}) ([]byte, error) {
	plain, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	enc, err := crypto.Encrypt(plain, s.key)
	if err != nil {
		return nil, err
	}
	return []byte(enc), nil
}

func (s *Store) decryptVal(data []byte, v interface{}) error {
	plain, err := crypto.Decrypt(string(data), s.key)
	if err != nil {
		return err
	}
	return json.Unmarshal(plain, v)
}

func (s *Store) SavePolicy(p *models.Policy) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketPolicies)
		data, err := s.encryptVal(p)
		if err != nil {
			return err
		}
		return b.Put([]byte(p.PolicyNo), data)
	})
}

func (s *Store) GetPolicy(policyNo string) (*models.Policy, error) {
	var p models.Policy
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketPolicies)
		v := b.Get([]byte(policyNo))
		if v == nil {
			return fmt.Errorf("policy not found: %s", policyNo)
		}
		return s.decryptVal(v, &p)
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) DeletePolicy(policyNo string) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketPolicies)
		return b.Delete([]byte(policyNo))
	})
}

func (s *Store) ListPolicies(filter func(*models.Policy) bool) ([]*models.Policy, error) {
	var policies []*models.Policy
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketPolicies)
		return b.ForEach(func(k, v []byte) error {
			var p models.Policy
			if err := s.decryptVal(v, &p); err != nil {
				return err
			}
			if filter == nil || filter(&p) {
				policies = append(policies, &p)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return policies, nil
}

func (s *Store) SaveEndorsement(e *models.Endorsement) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketEndorsements)
		data, err := s.encryptVal(e)
		if err != nil {
			return err
		}
		return b.Put([]byte(e.ID), data)
	})
}

func (s *Store) GetEndorsement(id string) (*models.Endorsement, error) {
	var e models.Endorsement
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketEndorsements)
		v := b.Get([]byte(id))
		if v == nil {
			return fmt.Errorf("endorsement not found: %s", id)
		}
		return s.decryptVal(v, &e)
	})
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *Store) ListEndorsementsByPolicy(policyNo string) ([]*models.Endorsement, error) {
	var list []*models.Endorsement
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketEndorsements)
		return b.ForEach(func(k, v []byte) error {
			var e models.Endorsement
			if err := s.decryptVal(v, &e); err != nil {
				return err
			}
			if e.PolicyNo == policyNo {
				list = append(list, &e)
			}
			return nil
		})
	})
	return list, err
}

func (s *Store) ListEndorsements(filter func(*models.Endorsement) bool) ([]*models.Endorsement, error) {
	var list []*models.Endorsement
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketEndorsements)
		return b.ForEach(func(k, v []byte) error {
			var e models.Endorsement
			if err := s.decryptVal(v, &e); err != nil {
				return err
			}
			if filter == nil || filter(&e) {
				list = append(list, &e)
			}
			return nil
		})
	})
	return list, err
}

func (s *Store) SaveClaim(c *models.Claim) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketClaims)
		data, err := s.encryptVal(c)
		if err != nil {
			return err
		}
		return b.Put([]byte(c.ID), data)
	})
}

func (s *Store) GetClaim(id string) (*models.Claim, error) {
	var c models.Claim
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketClaims)
		v := b.Get([]byte(id))
		if v == nil {
			return fmt.Errorf("claim not found: %s", id)
		}
		return s.decryptVal(v, &c)
	})
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListClaimsByPolicy(policyNo string) ([]*models.Claim, error) {
	var list []*models.Claim
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketClaims)
		return b.ForEach(func(k, v []byte) error {
			var c models.Claim
			if err := s.decryptVal(v, &c); err != nil {
				return err
			}
			if c.PolicyNo == policyNo {
				list = append(list, &c)
			}
			return nil
		})
	})
	return list, err
}

func (s *Store) ListClaims(filter func(*models.Claim) bool) ([]*models.Claim, error) {
	var list []*models.Claim
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketClaims)
		return b.ForEach(func(k, v []byte) error {
			var c models.Claim
			if err := s.decryptVal(v, &c); err != nil {
				return err
			}
			if filter == nil || filter(&c) {
				list = append(list, &c)
			}
			return nil
		})
	})
	return list, err
}

func (s *Store) SaveNCDRecord(r *models.NCDRecord) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketNCDRecords)
		data, err := s.encryptVal(r)
		if err != nil {
			return err
		}
		return b.Put([]byte(r.ID), data)
	})
}

func (s *Store) ListNCDRecordsByPolicy(policyNo string) ([]*models.NCDRecord, error) {
	var list []*models.NCDRecord
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketNCDRecords)
		return b.ForEach(func(k, v []byte) error {
			var r models.NCDRecord
			if err := s.decryptVal(v, &r); err != nil {
				return err
			}
			if r.PolicyNo == policyNo {
				list = append(list, &r)
			}
			return nil
		})
	})
	return list, err
}

func (s *Store) SaveReminder(r *models.RenewalReminder) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketReminders)
		data, err := s.encryptVal(r)
		if err != nil {
			return err
		}
		return b.Put([]byte(r.ID), data)
	})
}

func (s *Store) ListReminders(filter func(*models.RenewalReminder) bool) ([]*models.RenewalReminder, error) {
	var list []*models.RenewalReminder
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketReminders)
		return b.ForEach(func(k, v []byte) error {
			var r models.RenewalReminder
			if err := s.decryptVal(v, &r); err != nil {
				return err
			}
			if filter == nil || filter(&r) {
				list = append(list, &r)
			}
			return nil
		})
	})
	return list, err
}

func (s *Store) GetNextPolicyNo(prefix string) (string, error) {
	var seq int
	err := s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketMeta)
		key := []byte("policy_seq_" + prefix)
		v := b.Get(key)
		if v == nil {
			seq = 1
		} else {
			var err error
			seq, err = parseInt(string(v))
			if err != nil {
				seq = 1
			}
			seq++
		}
		return b.Put(key, []byte(fmt.Sprintf("%d", seq)))
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%08d", prefix, seq), nil
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

type RepairReport struct {
	BucketName      string   `json:"bucket_name"`
	TotalRecords    int      `json:"total_records"`
	CorruptRecords  int      `json:"corrupt_records"`
	CorruptKeys     []string `json:"corrupt_keys,omitempty"`
	RepairedRecords int      `json:"repaired_records"`
}

func (s *Store) Repair() ([]*RepairReport, error) {
	if err := s.db.Close(); err != nil {
		return nil, fmt.Errorf("close db for repair: %w", err)
	}

	cfg := config.AppConfig
	db, err := bbolt.Open(cfg.DBPath, 0600, &bbolt.Options{
		ReadOnly: false,
		Timeout:  30 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("reopen db failed: %w", err)
	}
	s.db = db

	err = s.db.Update(func(tx *bbolt.Tx) error {
		for _, name := range [][]byte{bucketPolicies, bucketEndorsements, bucketClaims, bucketNCDRecords, bucketReminders, bucketMeta} {
			b := tx.Bucket(name)
			if b == nil {
				if _, err := tx.CreateBucket(name); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("recreate buckets: %w", err)
	}

	bucketDefs := []struct {
		name   []byte
		label  string
		sample interface{}
	}{
		{bucketPolicies, "policies", &models.Policy{}},
		{bucketEndorsements, "endorsements", &models.Endorsement{}},
		{bucketClaims, "claims", &models.Claim{}},
		{bucketNCDRecords, "ncd_records", &models.NCDRecord{}},
		{bucketReminders, "reminders", &models.RenewalReminder{}},
	}

	var reports []*RepairReport

	for _, bd := range bucketDefs {
		report := &RepairReport{BucketName: bd.label}

		var corruptKeys []string
		var totalRecords int

		err = s.db.View(func(tx *bbolt.Tx) error {
			b := tx.Bucket(bd.name)
			if b == nil {
				return nil
			}
			return b.ForEach(func(k, v []byte) error {
				totalRecords++
				if err := s.decryptVal(v, bd.sample); err != nil {
					corruptKeys = append(corruptKeys, string(k))
				}
				return nil
			})
		})
		if err != nil {
			report.TotalRecords = totalRecords
			report.CorruptRecords = len(corruptKeys)
			report.CorruptKeys = corruptKeys
			reports = append(reports, report)
			continue
		}

		report.TotalRecords = totalRecords
		report.CorruptRecords = len(corruptKeys)
		report.CorruptKeys = corruptKeys

		if len(corruptKeys) > 0 {
			var repaired int
			err = s.db.Update(func(tx *bbolt.Tx) error {
				b := tx.Bucket(bd.name)
				if b == nil {
					return nil
				}
				for _, key := range corruptKeys {
					if err := b.Delete([]byte(key)); err == nil {
						repaired++
					}
				}
				return nil
			})
			if err != nil {
				reports = append(reports, report)
				continue
			}
			report.RepairedRecords = repaired
		}

		reports = append(reports, report)
	}

	return reports, nil
}

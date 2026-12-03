package main

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newTestParcelStore(t *testing.T) ParcelStore {
	t.Helper()

	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "tracker.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	_, err = db.Exec(`CREATE TABLE parcel (
		number INTEGER PRIMARY KEY AUTOINCREMENT,
		client INTEGER NOT NULL,
		status VARCHAR(128) NOT NULL,
		address VARCHAR(512) NOT NULL,
		created_at TEXT NOT NULL
	)`)
	require.NoError(t, err)

	return NewParcelStore(db)
}

func addTestParcel(t *testing.T, store ParcelStore, parcel Parcel) Parcel {
	t.Helper()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Positive(t, id)
	parcel.Number = id
	return parcel
}

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	store := newTestParcelStore(t)
	parcel := addTestParcel(t, store, getTestParcel())

	storedParcel, err := store.Get(parcel.Number)
	require.NoError(t, err)
	require.Equal(t, parcel, storedParcel)

	require.NoError(t, store.Delete(parcel.Number))

	_, err = store.Get(parcel.Number)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	for _, status := range []string{ParcelStatusRegistered, ParcelStatusSent, ParcelStatusDelivered} {
		t.Run(status, func(t *testing.T) {
			store := newTestParcelStore(t)
			parcel := getTestParcel()
			parcel.Status = status
			parcel = addTestParcel(t, store, parcel)
			otherParcel := addTestParcel(t, store, getTestParcel())

			newAddress := "Москва, ул. О'Коннора, д. 5"
			require.NoError(t, store.SetAddress(parcel.Number, newAddress))

			if status == ParcelStatusRegistered {
				parcel.Address = newAddress
			}
			storedParcel, err := store.Get(parcel.Number)
			require.NoError(t, err)
			require.Equal(t, parcel, storedParcel)

			storedOtherParcel, err := store.Get(otherParcel.Number)
			require.NoError(t, err)
			require.Equal(t, otherParcel, storedOtherParcel)
		})
	}
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	store := newTestParcelStore(t)
	parcel := addTestParcel(t, store, getTestParcel())
	otherParcel := addTestParcel(t, store, getTestParcel())

	for _, status := range []string{ParcelStatusSent, ParcelStatusDelivered} {
		t.Run(status, func(t *testing.T) {
			require.NoError(t, store.SetStatus(parcel.Number, status))
			parcel.Status = status

			storedParcel, err := store.Get(parcel.Number)
			require.NoError(t, err)
			require.Equal(t, parcel, storedParcel)

			storedOtherParcel, err := store.Get(otherParcel.Number)
			require.NoError(t, err)
			require.Equal(t, otherParcel, storedOtherParcel)
		})
	}
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	store := newTestParcelStore(t)
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcels[1].Status = ParcelStatusSent
	parcels[1].Address = "second test address"
	parcels[2].Status = ParcelStatusDelivered
	parcels[2].Address = "third test address"

	client := 12345
	for i := range parcels {
		parcels[i].Client = client
		parcels[i] = addTestParcel(t, store, parcels[i])
	}

	addTestParcel(t, store, getTestParcel())

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))
	require.ElementsMatch(t, parcels, storedParcels)
}

func TestGetNotFound(t *testing.T) {
	store := newTestParcelStore(t)

	_, err := store.Get(1)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestGetByClientNotFound(t *testing.T) {
	store := newTestParcelStore(t)
	addTestParcel(t, store, getTestParcel())

	parcels, err := store.GetByClient(12345)
	require.NoError(t, err)
	require.Empty(t, parcels)
}

func TestDelete(t *testing.T) {
	for _, status := range []string{ParcelStatusRegistered, ParcelStatusSent, ParcelStatusDelivered} {
		t.Run(status, func(t *testing.T) {
			store := newTestParcelStore(t)
			parcel := getTestParcel()
			parcel.Status = status
			parcel = addTestParcel(t, store, parcel)
			otherParcel := addTestParcel(t, store, getTestParcel())

			require.NoError(t, store.Delete(parcel.Number))

			storedParcel, err := store.Get(parcel.Number)
			if status == ParcelStatusRegistered {
				require.ErrorIs(t, err, sql.ErrNoRows)
			} else {
				require.NoError(t, err)
				require.Equal(t, parcel, storedParcel)
			}

			storedOtherParcel, err := store.Get(otherParcel.Number)
			require.NoError(t, err)
			require.Equal(t, otherParcel, storedOtherParcel)
		})
	}
}

package main

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")

	if err != nil {
		require.NoError(t, err)
	}

	clientID := 1

	// напиши тест здесь

	res, err := selectClient(db, clientID)
	require.NoError(t, err)

	assert.Equal(t, clientID, res.ID)
	assert.NotEmpty(t, res.Birthday)
	assert.NotEmpty(t, res.Email)
	assert.NotEmpty(t, res.FIO)
	assert.NotEmpty(t, res.Login)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")

	if err != nil {
		require.NoError(t, err)
	}

	clientID := -1

	// напиши тест здесь
	res, err := selectClient(db, clientID)

	assert.ErrorIs(t, err, sql.ErrNoRows)

	assert.Empty(t, res.ID)
	assert.Empty(t, res.Birthday)
	assert.Empty(t, res.Email)
	assert.Empty(t, res.FIO)
	assert.Empty(t, res.Login)

}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")

	if err != nil {
		require.NoError(t, err)
	}

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	res, err := insertClient(db, cl)
	require.NotEmpty(t, res)
	require.NoError(t, err)
	cl.ID = res

	check, err := selectClient(db, cl.ID)
	require.NoError(t, err)
	assert.Equal(t, cl, check)

}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")

	if err != nil {
		require.NoError(t, err)
	}

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	res, err := insertClient(db, cl)
	require.NotEmpty(t, res)
	require.NoError(t, err)
	cl.ID = res

	_, err = selectClient(db, cl.ID)
	require.NoError(t, err)

	err = deleteClient(db, cl.ID)
	require.NoError(t, err)

	_, err = selectClient(db, cl.ID)

	require.ErrorIs(t, err, sql.ErrNoRows)
}

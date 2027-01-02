package cosmosdb_test

import (
	"context"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/cosmos/armcosmos/v3"
	"github.com/stretchr/testify/require"
)

func putTaggedSQLDatabase(t *testing.T, env sqlEnv, tags map[string]*string) map[string]*string {
	t.Helper()

	poller, err := env.sql.BeginCreateUpdateSQLDatabase(context.Background(), tsGroup, tsAccount, tsDB,
		armcosmos.SQLDatabaseCreateUpdateParameters{
			Tags: tags,
			Properties: &armcosmos.SQLDatabaseCreateUpdateProperties{
				Resource: &armcosmos.SQLDatabaseResource{ID: to.Ptr(tsDB)},
			},
		}, nil)
	require.NoError(t, err)

	res, err := poller.PollUntilDone(context.Background(), nil)
	require.NoError(t, err)

	return res.Tags
}

func putTaggedSQLContainer(t *testing.T, env sqlEnv, tags map[string]*string) map[string]*string {
	t.Helper()

	poller, err := env.sql.BeginCreateUpdateSQLContainer(context.Background(), tsGroup, tsAccount, tsDB, tsChild,
		armcosmos.SQLContainerCreateUpdateParameters{
			Tags:       tags,
			Properties: &armcosmos.SQLContainerCreateUpdateProperties{Resource: sqlTestContainer(-1)},
		}, nil)
	require.NoError(t, err)

	res, err := poller.PollUntilDone(context.Background(), nil)
	require.NoError(t, err)

	return res.Tags
}

// TestSDKSQLDatabaseTags checks that a SQL database answers the tags of its last
// PUT, on the PUT itself, a GET and a list.
func TestSDKSQLDatabaseTags(t *testing.T) {
	ctx := context.Background()
	env := newSQLEnv(t)
	tags := map[string]*string{"env": to.Ptr("dev")}

	env.createAccount(t, tsGroup, tsAccount, "eastus")
	require.Equal(t, tags, putTaggedSQLDatabase(t, env, tags))

	got, err := env.sql.GetSQLDatabase(ctx, tsGroup, tsAccount, tsDB, nil)
	require.NoError(t, err)
	require.Equal(t, tags, got.Tags)

	page, err := env.sql.NewListSQLDatabasesPager(tsGroup, tsAccount, nil).NextPage(ctx)
	require.NoError(t, err)
	require.Len(t, page.Value, 1)
	require.Equal(t, tags, page.Value[0].Tags)

	require.Empty(t, putTaggedSQLDatabase(t, env, nil))
}

// TestSDKSQLContainerTags checks that a SQL container answers the tags of its
// last PUT, on the PUT itself, a GET and a list, and not those of its database.
func TestSDKSQLContainerTags(t *testing.T) {
	ctx := context.Background()
	env := newSQLEnv(t)
	tags := map[string]*string{"env": to.Ptr("dev")}

	env.createAccount(t, tsGroup, tsAccount, "eastus")
	putTaggedSQLDatabase(t, env, map[string]*string{"env": to.Ptr("db")})
	require.Equal(t, tags, putTaggedSQLContainer(t, env, tags))

	got, err := env.sql.GetSQLContainer(ctx, tsGroup, tsAccount, tsDB, tsChild, nil)
	require.NoError(t, err)
	require.Equal(t, tags, got.Tags)

	page, err := env.sql.NewListSQLContainersPager(tsGroup, tsAccount, tsDB, nil).NextPage(ctx)
	require.NoError(t, err)
	require.Len(t, page.Value, 1)
	require.Equal(t, tags, page.Value[0].Tags)

	require.Empty(t, putTaggedSQLContainer(t, env, nil))
}

// TestSDKMongoTags checks that a Mongo database and collection answer their
// tags.
func TestSDKMongoTags(t *testing.T) {
	ctx := context.Background()
	env := newMongoEnv(t)
	tags := map[string]*string{"env": to.Ptr("dev")}

	env.createAccount(t, tsGroup, tsAccount, "eastus")

	dbPoller, err := env.mongo.BeginCreateUpdateMongoDBDatabase(ctx, tsGroup, tsAccount, tsDB,
		armcosmos.MongoDBDatabaseCreateUpdateParameters{
			Tags: tags,
			Properties: &armcosmos.MongoDBDatabaseCreateUpdateProperties{
				Resource: &armcosmos.MongoDBDatabaseResource{ID: to.Ptr(tsDB)},
			},
		}, nil)
	require.NoError(t, err)

	db, err := dbPoller.PollUntilDone(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, tags, db.Tags)

	collPoller, err := env.mongo.BeginCreateUpdateMongoDBCollection(ctx, tsGroup, tsAccount, tsDB, tsChild,
		armcosmos.MongoDBCollectionCreateUpdateParameters{
			Tags: tags,
			Properties: &armcosmos.MongoDBCollectionCreateUpdateProperties{
				Resource: &armcosmos.MongoDBCollectionResource{ID: to.Ptr(tsChild)},
			},
		}, nil)
	require.NoError(t, err)

	_, err = collPoller.PollUntilDone(ctx, nil)
	require.NoError(t, err)

	got, err := env.mongo.GetMongoDBCollection(ctx, tsGroup, tsAccount, tsDB, tsChild, nil)
	require.NoError(t, err)
	require.Equal(t, tags, got.Tags)
}

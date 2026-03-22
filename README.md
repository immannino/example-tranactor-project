# Example Transactor Project

This is a project setup for a Reddit comment to provide a code sample on one way to integrate a service layer transactor into a DDD-esque project with sqlc.

## Key Components

### sqlc

This project uses plain `sqlc` conventions as any other projects. Sqlc is treated as a Data API that is an adapter to the domain, but not domain specific.

### Transactor interface

Influenced from [https://www.kaznacheev.me/posts/en/clean-transactions-in-hexagon](https://www.kaznacheev.me/posts/en/clean-transactions-in-hexagon)

`internal/common/domain`

```golang
// Transactor defines a Transaction Port interface
type Transactor interface {
	// Manage a transactions
	WithinTransaction(context.Context, func(ctx context.Context) error) error
}
```

This is a lightweight interface for abstracting out the implementation of datase transactions within the application. This is hoisted into it's own service to help with composability.

It's implementation is in [internal/common/adapters/postgres_transactor.go](internal/common/adapters/postgres_transactor.go).

### pkg/Postgres

The postgres (or any db connection) is wrapped in it's own Interface. This is primarily imported directly into Repository implementations and the Transactor. 

The interface has a notable helper method `WithQtx(ctx context.Context) orm.Querier`. This method checks if a `Tx` exists in context and provides a Tx-aware sqlc orm, or provides one with the default db connection. This method is primarily for composability and is a shorthand for otherwise copy paste throughout the application.

### DDD Context

Each bounded context lives within `internal/`. Depending on the size of the project, there can be larger "bloated" domains for simplicity, or many small domains / nested domains to help with developer cognitive load.

In this example there is the `customer` domain. This is composed of the following:

- [User](internal/customer/domain/user.go) structure for the customer user
- [Repository](internal/customer/domain/repository.go) interface for generalized repository-esque actions
- [UserService](internal/customer/domain/service.go) specialized service for dealing with users

#### Repository Adapter

Repository methods are implemented in `adapters/`. In this example there is `internal/customer/adapters/postgres_repository.go` which takes in our `postgres.Postgres` interface and implemented the `Repository` interface. For the most part, this implementation is a Postgres specific passthrough to our Data API (sqlc). There should be minimum functionality outside of just wrapping the DB calls.

#### Mapper

A common pattern we use is a `mapper/` package for handling domain model mappings. These typically go in either direction: domain -> db model or db model to domain, http model -> domain or domain to http response model, depending on the feature implementation. Most of these end up being YAGNI until theres copy paste 3-4 times, but I generally like the pattern.

#### Service

The user service is implemented in `service/`. This is our core "application" or business logic aparatus in the app. Logging, repostiory orchestration and asserting/executing business rules are all done in this layer. Prefer many small services to a large bloated service and compose them as necessary.

### Example with Transactor

In the `UserService` we have a `CreateUser` method that is in charge of creating a single user. If we wanted to expand to some requirement where a process needs to batch these creations, we can quickly add a wrapper method `CreateUsers` that loops over each input to create a user.

To ensure this operation is atomic, we can use our `Transactor` from above and wrap the looping mechanism to easily execute the creations in a db Transaction.

Example:

```golang

// internal/customer/service/user_service.go

func (u *userServiceImpl) CreateUsers(ctx context.Context, input []*domain.CreateUserInput) ([]*domain.User, error) {
	log := u.log.With(slog.String("Method", "CreateUsers"))

	result := make([]*domain.User, len(input))
	err := u.txer.WithinTransaction(ctx, func(txCtx context.Context) error {
		for i, v := range input {
			user, txErr := u.CreateUser(txCtx, v)
			if txErr != nil {
				// Logged in other service, otherwise log
				return txErr
			}

			result[i] = user
		}

		return nil
	})
	if err != nil {
		log.Error("error within transaction", slog.Any("error", err))
		return nil, err
	}

	return result, nil
}
```

This example is trivial but starts to shine when dealing with many services in more complex business operations. You could have an inventory management system that is calls N number of services which may create or update 1 or more DB items per call. This pattern allows for each service to enforce its own atomicity where it is composed, but shares the same Transaction across the lifecycle without changing the complexity of the implementations.

### Gotcha's / Footguns

The only real gotcha with this pattern is ensuring that all immediately scoped calls within the closure use their scoped `context.Context` and not the parent `context.Context`. If you're affecting the state of the DB within the scope of that txn, it can abort the current transaction and potentially write to the DB in a non-atomic state causing unbounded issues.

**For example, trying to read from the live db when write is in Tx**

If we try to read the item we just created with the wrong ctx, it won't exist and will perpetually fail this method.

```golang
func (s *srvc) Method(parentCtx context.Context) error {
        return s.txer.WithinTransaction(parentContext, func (childCtx context.Context) error {
                // 1. Do something that affects state
                err = s.repo.CreateSomething(childCtx)

                // 2. Read that thing
                err = s.repo.GetSomething(parentCtx)
                if err != nil {
                        // That thing doesn't exist because the tx hasn't been committed
                }
                return nil
        })
}
```

**Another example, creating a couple resources, but one is in the wrong tx**

If we have a more complex transaction that creates a few items, and one accidentally uses the parent context, that write is immediately written to the Live DB. If some sibling call fails to abort the transaction, everything else will abort except that call. 

```golang
func (s *srvc) Method(parentCtx context.Context) error {
        return s.txer.WithinTransaction(parentContext, func (childCtx context.Context) error {
                // 1. Create is staged in Tx
                one, err := s.repo.CreateSomething(childCtx)

                // 2. Create succeeds against LIVE database, this won't get rolled back
                two, err := s.repo.CreateSomeOtherThing(parentCtx)

                // 3. Something aborts the Tx
                three, err := s.repo.SomeActionThatFails(childCtx)
                if err != nil {
                        return err // <- Returning err aborts the Tx
                }
                return nil
        })
}
```

---

One way that we enforce this is from a homegrown `go tool` that is enforced in CI and asserts that the child calls all use the locally scoped `context.Context`. Its not perfect but has worked.

## Thoughts

This is the chosen pattern we've used for a few years now. Our primary service is a large monolithic Go backend that services a financial application. Many of the operations that we built upon need to be assumed atomic for guaranteed consisitency and this pattern helps us ensure that.

I can't argue its the right way or anything, its just our way for now. The transactor pattern is especially useful in cases where we want to avoid tricky boilerplate or enforce a risky pattern. Its more of a convention helps enforce a certain developer behavior.

I am primarily sharing this in response to a reddit comment, but love these types of discussions to help share ideas and learn how others operate their projects in their environments.

-Tony
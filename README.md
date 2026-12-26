# Bank Payment
[![linter](https://github.com/lonecalvary78/bank-payment/actions/workflows/linter.yaml/badge.svg)](https://github.com/lonecalvary78/bank-payment/actions/workflows/linter.yaml)

A showcase for the payment in online banking application

## Shared Modules
- **common-model** provides all models that can be used across services(APIRequest, APIResponse, APIError, and Money datatype)
- **common-validator** provides the validation function which can be used for validating any payload in any service  

## Stacks
- **Language**: Go
- **LIbraries**: net/http, sonic
- **Database**: PostgreSQL
- **Migration**: goose
- **Cloud**: AWS
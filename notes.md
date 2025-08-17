# Go LB

## About
A load balancer in go, for traffic distribution
contains: 
- http endpoint
- health checker
- db pool maintainer

dev:
- main service make a service object and starts all services one by one
- start with endpoints pool loading from db
- start ip health checkup
- start db pool refresher service that will load data from db at regular interval
- start http server

internal components:
- logger - zaplog to file
- db connection to mysql
- redis pool in memory for data pool


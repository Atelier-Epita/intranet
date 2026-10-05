# Deployment

You must follow best practicies for scaling and deployment especially for database read / write nodes over a cluster

## Testing

You will have to implement a docker compose to be able to test the app easly locally

## Production

Production deployment is outside the scope but should be easly customized
it will happen over kubernetes and every service should easly be able to scale

the app should be able to be easly customised as such you should make heavy usage of env vars

## Docker images

Each service should be able to be built using a docker image, docker images must be kept light weight and optimized

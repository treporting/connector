#
# docker image build -t viewer-connector .
#

#
# stage: build react-app
#
FROM node:24-alpine AS builder

WORKDIR /app
# add `/app/node_modules/.bin` to $PATH
ENV PATH /app/node_modules/.bin:$PATH
# install dependencies
#
#	package*.json is both files: package.json and the committed lock.
#
#	npm ci, not npm install. It installs exactly the tree package-lock.json
#	records and fails when the two disagree, so the image is the same one on
#	any day and any machine. `npm install` resolved the caret ranges afresh
#	every build - that is how a build with no change on our side broke, see
#	.gitignore next to this file.
#
#	Not --silent: it hid the actual npm error and left "exit code: 1" as the
#	whole diagnosis.
COPY package*.json .
COPY webpack.config.js .
RUN npm ci --no-audit --no-fund
# copy source and static files
COPY ./src ./src
COPY ./dist ./dist
# build
# the build's own number, into the bundle
#
#	VIEWER_BUILD is `git rev-list --count HEAD`, read by webpack's DefinePlugin
#	and shown at the left end of the status band, as in viewer-trace. The
#	pages carried a version written in by hand until now. git cannot be read
#	in here; the build passes the value.
ARG VIEWER_BUILD=
ENV VIEWER_BUILD=$VIEWER_BUILD
RUN npm run build

#	the source maps are for the object code report and not for the pages
RUN rm -f dist/*.map
# tells Docker which network port your container listens on 
# also defined at starting webpack
#EXPOSE 3000
# start app
#CMD ["npm", "run", "dev"] 

#
# stage: copy *.js to served by nginx
#
#	Pinned to a stable minor, not to the "stable" tag, which moves. 1.19.0 was
#	from June 2020 and stood here until 2026-08-25; this container is the only
#	thing in the stack that opens a port outward.
#
#	-alpine because this stage only copies static files in and serves them, so
#	nothing here needs a debian base - and the image drops from ~97 MB to a
#	fraction of it.
FROM nginx:1.30-alpine

# copy Nginx configuration file to the container
COPY nginx.conf /etc/nginx/
#
WORKDIR /usr/share/nginx/html
RUN rm -rf ./*
# copy hosted files from build stage before
COPY --from=builder /app/dist .

EXPOSE 80
ENTRYPOINT ["nginx", "-g", "daemon off;"]

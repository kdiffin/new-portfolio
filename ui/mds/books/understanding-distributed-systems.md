The rest of the chapters will be added as I progress further through this book, I started reading this book on and off from February 2026.

## Scalability

> _Treat servers like cattle, not pets_
- Bill Baker

## Chapter 14. Http Caching 

- the `Cache-Control` header is sent to the client (a TTL) which lets the client know for how long they should cache the resource. That is also why ctrl shift R results in a new resource being requested. `etag` is a version of the resource.

![Sequence diagram showing a client accessing a resource for the first time with a cache miss](/static/img/http-cache-flow.png)

*Figure 14.1: A client accessing a resource for the first time (the Age header contains the time in seconds the object was in the cache).*

- You may check whether a resource has expired by sending the `If-None-Match: "v0.1"` header (the version is the version in the etag). a response with code 304 indicates that the resource has not been changed.

![Sequence diagram showing a client accessing a stale cached resource using If-None-Match](/static/img/http-cache-flow-if-none-match.png)

*Figure 14.2: A client accessing a stale resource.*

- Try to keep static assets immutable, so that they can be cached aggressively, if they need be updated, change the URL.
 
### Chapter 14.1 Reverse Proxy.

![Diagram showing a reverse proxy acting as an intermediary between client and server](/static/img/reverse-proxy.png)

*Figure 14.3: A reverse proxy acts as an intermediary between the clients and the servers.*

- Reverse proxies sit in front of the server and are transparent to clients.
- They can be used to load balance, authenticate on behalf of the server, terminate TLS, compress sizes for the server, or rate limit. These all take away complexity from the server / service which should instead focus on business logic.

## Chapter 15. Content delivery networks.

globally distributed reverse proxies which cache static assets.

### Chapter 15.1. Overlay Networks.

- the main benefit of a CDN is not caching, but bringing resources closer to the user and eliminating hops from the faulty global network.
- CDNs are sometimes placed at internet exchange points, where ISP's connect to eachother. This way hops are brief.
- [global load balancing can be implemented via DNS](https://sre.google/sre-book/load-balancing-frontend/)

> [!important] important davud!!
> please read this article and provide a sub section on it. Yes I am referring to myself in third person.

CDNs can be used to implement TCP session initiation overhead (with the server) by maintaining an open TCP session with an optimal window size.

![CDN TCP optimization trick](/static/img/cdn-tcp.png)

*Figure 15.1: A CDN reduces the round trip time of network calls for clients and the load for the origin server.*

### Chapter 15.2. Caching 

The more dispersed your CDN is (the more edge servers you have) the less cache hits you get, which increases load on the server, as edge nodes have to hit the origin server for the resource. A way to mitigate this is to partition the data within the CDN cluster to differnent servers, each responsible for a certain subsection of your CDN network. 

`my own opinion`: This seems like the type of solution that is applicable only to highly highly distributed systems where RPS is through the roof. This also seems to be a good example and argument for partitioning. (which will be the next chapter covered by the book)

## Chapter 31. Monitoring.
Monitoring is the act of observing a system to check its health, status, or behaviour.

### Chapter 31.4. Alerts.
- an alert has to be actionable and tied to something with real system impact (SLO in the book's example)
- Recall is the percentage of significant events that triggered an alert (E_a/E)
- Precision is the ratio of significant events over all alerts (E_s/A)
- Burn rate is defined as the percentage of the error budget consumed over the percentage of the SLO time window that has elapsed (Err_b/T_slo)
  - this is the rate of exhaustion of the error budget. It can be used for alerting somebody on call if it is draining at too high of a rate.
- When an alert triggers, it should link to a runbook and a list of actions that the engineer should take (if possible).

### Chapter 31.5. Dashboards.
> Good dashboards don't happen by coincidence.

- Every dashboard should be made with the user in mind, based on what they want to see and at which level of detail.
- Dashboards can be used to quantify the impact of incidents on users by checking how much of the SLO error rate it burned. (SLO dashboard)

![Diagram showing Public API, SLO, and Service C dashboards around an API gateway and three services](/static/img/uds-dashboard-types.png)

*Figure 31.3: Types of dashboards.*

- A Public API dashboard shows statistics of the public API of a service / system. This includes:
  - Request count, request size, response type and response size.
  - **(Request statistics)** How much time certain requests took, requests that might've failed, health of the external dependencies.
  - Counts per response type (**# of GET, POST, PUT etc.**)
- Service dashboard is the metrics for all of the downstream and upstream dependencies of a service.
- **Best practices:**
  - Use a universal timestamp (UTC)
  - Keep the most important metrics at the top
  - Configure dashboards via git
  - Keep one chart to having metrics of similar ranges (min and max of each line is similar)
  - Keep horizontal lines for alert thresholds.
  - Add runbooks, a description, related dashboards, and escalation contacts to each chart.
  - Keep vertical lines for each relevant deployment (let's say you committed a new "performance boost", the vertical line shows if that performance boost is actually valid.)

![Time-series chart of server requests with a vertical dashed annotation marking an event](/static/img/uds-dashboard-deployment-marker.png)

*Grafana vertical annotation marker. Source: Grafana Labs / [Annotate visualizations | Grafana Cloud documentation](https://grafana.com/docs/grafana-cloud/learn-and-build/visualizations/dashboards/build-dashboards/annotate-visualizations/).*

### Chapter 31.6. On call.
- Make the developers be responsible for the resiliency and operability of a system. It is better for the developer himself to be on call as they know the intricacies of the system.
- All communication regarding the steps taken to resolve an incident should be done in an org wide chat which can be seen by other engineers.
- The first step is always mitigation. Only after that do you resolve the root cause.
- If an incident eats up too much of the SLO budget, a postmortem should be written. A postmortem outlines the root cause, is blameless, and explains how to prevent it in the future.

## Chapter 32. Observability.

Observability is hard. At the heart of everything lies the tradeoffs between precision and performance: both in terms of processing speed, and utilization (of disk, memory, and the CPU).

- Observability is a superset of monitoring. Monitoring is mostly for viewing the health of a system, whereas observability may help an operator gain deeper insights unto the system.
- Observability must have rich context, as you can never know upfront what information you will need when debugging: testing / validating hypotheses. 
- Event logs and Traces are for debugging. These tools of observability help to understand the root cause, where metrics are more for health checks.
- Metrics are for system health monitoring and are stored as time series. They suffer when there is high cardinality (as mentioned in the previous chapter)


### Chapter 32.1. Logs.

Structured logs (json) is preferrable over text, as it may be filtered for. This "feels" lower dimensionality than text to me, because, well, there are keys which you may filter or somehow optimize by, instead of searching raw text (raw text feels like you'd need some sort of vector / embedding funky stuff going on.

- Logs are typically dumped to files on the disk, which are sent by an agent to a collector (AWS CW logs, ELK, VictoriaLogs), sync-ly.
- Logs are useful for tracking rare bugs and things which are squashed when averaging in metrics.
- Always use a performant asynchronous logger that does not block on disk write.
- Storing and processing logs are pretty expensive. (something I never thought about before this year). -> because of high dimensionality
- An event should describe "one unit of work", so for example one request made by a user end to end, this can be achieved in code by passing a context object of the log.
- Always strip/censor personal data.
- Keep costs low by adding logging levels (info, debug, error) and only emitting error to the collector in prod for example.

### Chapter 32.2. Traces.

A trace is a collection of events that happened within a (distributed) system within a time period. Traces help when trying to identify failures / behaviour from a request / transaction that spans multiple services.

- Tracing is difficult because:
    - It's hard to retrofit, every single log needs to carry a trace ID
    - Services that are used for the same request need to carry over the trace ID and respect it.
- Tracing can be used for identifying rare bugs or very specific issues that come from user tickets
- Tracing can be used to see which requests hit which portion of a distributed system. This is useful for rate limiting for example as you can see how many of user requests / transactions pass through which portion of the system. 
- This sort of "seeing which services are being hit" may also be useful for identifying bottlenecks, as slow requests may be hitting only a specific subset of services.


### Off Topic: Circuit breakers

The Circuit breaker design pattern stops failures from cascading by immediately failing requests that hit a recovering / faulty / unready node. This has some benefits over an exponential backoff / timeout based approach, mainly in that it can allow the faulty node to recover more easily. 

![Circuit breaker closed and open state sequence diagrams](/static/img/circuit-breaker.png)

*[https://en.wikipedia.org/wiki/Circuit_breaker_design_pattern](https://en.wikipedia.org/wiki/Circuit_breaker_design_pattern)*


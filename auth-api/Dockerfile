FROM maven:3.9-eclipse-temurin-17-alpine AS build
WORKDIR /app
COPY pom.xml .
COPY src ./src
RUN mvn package -DskipTests

FROM eclipse-temurin:17-jre-alpine
WORKDIR /app
COPY --from=build /app/target/auth-api-1.0.jar app.jar
EXPOSE 8001
CMD ["java", "-Xmx128m", "-jar", "app.jar"]
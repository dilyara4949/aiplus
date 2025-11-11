create table if not exists employees (
                                         id varchar primary key,
                                         first_name varchar not null,
                                         last_name varchar not null,
                                         middle_name varchar,
                                         phone varchar,
                                         city varchar
);
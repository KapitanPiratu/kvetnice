/*
* =============================== 
* Schema of the skaut web project
* ===============================
*
* FK schema: fk_<child table>_<parent table>
*
* TODO:
* - fine tune varchar sizes
* - fine tune the enums naming
*/

create table if not exists user (
    id varchar(36) primary key, -- uuid - needs to be generated via backend
    username varchar(255) not null,
    pwd varchar(255) not null, -- password hash
    role enum('admin', 'editor') not null
);

create table if not exists unit (
    id varchar(36) primary key, -- uuid
    name varchar(255) not null,
    banner_url varchar(2048),
    description_md text, -- markdown in plaintext
    url_slug varchar(255) not null
);

create table if not exists meeting (
    id varchar(36) primary key, -- uuid
    unit_id varchar(36) not null,
    name varchar(255) not null,
    time varchar(255),
    contact varchar(255),
    constraint fk_meeting_unit
        foreign key (unit_id) references unit (id)
        on update cascade
        on delete restrict
);

create table if not exists contact (
    id varchar(36) primary key, -- uuid
    name varchar(255) not null,
    tel_number varchar(16), -- format "+420 xxx xxx xxx"
    email varchar(320),
    photo_url varchar(2048)
);

create table if not exists unit_contact (
    unit_id varchar(36) not null,
    contact_id varchar(36) not null,
    primary key (unit_id, contact_id),
    type enum('leader', 'reporter') not null,
    role_display varchar(255) not null,
    constraint fk_unit_contact_unit
        foreign key (unit_id) references unit (id)
        on update cascade
        on delete cascade,
    constraint fk_unit_contact_contact
        foreign key (contact_id) references contact (id)
        on update cascade
        on delete cascade
);

create table if not exists sponsor (
    id varchar(36) primary key, -- uuid
    description_md text,
    url varchar(2048),
    logo_url varchar(2048)
);

create table if not exists clubhouse (
    id varchar(36) primary key, -- uuid
    calendar_url varchar(2048),
    form_url varchar(2048),
    description_md text,
    faq_md text
);
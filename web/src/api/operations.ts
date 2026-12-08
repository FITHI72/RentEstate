// GraphQL-операции клиента. Фрагменты переиспользуются в запросах,
// чтобы кэш Apollo нормализовал объекты по id.
import { gql } from "@apollo/client";

export const PROPERTY_CARD = gql`
  fragment PropertyCard on Property {
    id
    title
    type
    city
    address
    area
    rooms
    floor
    pricePerMonth
    deposit
    status
    photos {
      id
      url
    }
  }
`;

export const ME = gql`
  query Me {
    me {
      id
      email
      fullName
      phone
      role
    }
  }
`;

export const LOGIN = gql`
  mutation Login($email: String!, $password: String!) {
    login(email: $email, password: $password) {
      token
      user {
        id
        email
        fullName
        phone
        role
      }
    }
  }
`;

export const REGISTER = gql`
  mutation Register($input: RegisterInput!) {
    register(input: $input) {
      token
      user {
        id
        email
        fullName
        phone
        role
      }
    }
  }
`;

export const SEARCH_PROPERTIES = gql`
  ${PROPERTY_CARD}
  query SearchProperties($filter: PropertyFilter, $limit: Int, $offset: Int) {
    properties(filter: $filter, limit: $limit, offset: $offset) {
      total
      items {
        ...PropertyCard
      }
    }
  }
`;

export const PROPERTY_DETAILS = gql`
  ${PROPERTY_CARD}
  query PropertyDetails($id: ID!) {
    property(id: $id) {
      ...PropertyCard
      description
      createdAt
      owner {
        id
        fullName
        phone
        email
      }
    }
  }
`;

export const MY_PROPERTIES = gql`
  ${PROPERTY_CARD}
  query MyProperties {
    myProperties {
      ...PropertyCard
      description
    }
  }
`;

export const CREATE_PROPERTY = gql`
  ${PROPERTY_CARD}
  mutation CreateProperty($input: PropertyInput!) {
    createProperty(input: $input) {
      ...PropertyCard
      description
    }
  }
`;

export const UPDATE_PROPERTY = gql`
  ${PROPERTY_CARD}
  mutation UpdateProperty($id: ID!, $input: PropertyInput!, $status: PropertyStatus) {
    updateProperty(id: $id, input: $input, status: $status) {
      ...PropertyCard
      description
    }
  }
`;

export const UPLOAD_PHOTO = gql`
  mutation UploadPhoto($propertyId: ID!, $file: Upload!) {
    uploadPropertyPhoto(propertyId: $propertyId, file: $file) {
      id
      url
    }
  }
`;

const APPLICATION_FIELDS = gql`
  fragment ApplicationFields on Application {
    id
    message
    startDate
    months
    status
    createdAt
    property {
      id
      title
      city
      address
      pricePerMonth
    }
    tenant {
      id
      fullName
      phone
      email
    }
    landlord {
      id
      fullName
    }
  }
`;

export const APPLY = gql`
  ${APPLICATION_FIELDS}
  mutation Apply($input: ApplyInput!) {
    applyForProperty(input: $input) {
      ...ApplicationFields
    }
  }
`;

export const MY_APPLICATIONS = gql`
  ${APPLICATION_FIELDS}
  query MyApplications {
    myApplications {
      ...ApplicationFields
    }
  }
`;

export const INCOMING_APPLICATIONS = gql`
  ${APPLICATION_FIELDS}
  query IncomingApplications {
    incomingApplications {
      ...ApplicationFields
    }
  }
`;

const LEASE_FIELDS = gql`
  fragment LeaseFields on Lease {
    id
    number
    startDate
    endDate
    monthlyRent
    deposit
    status
    createdAt
    property {
      id
      title
      city
      address
    }
    tenant {
      id
      fullName
      phone
    }
    landlord {
      id
      fullName
      phone
    }
    payments {
      id
      period
      dueDate
      amount
      status
      paidAt
    }
  }
`;

export const APPROVE_APPLICATION = gql`
  ${LEASE_FIELDS}
  mutation Approve($id: ID!) {
    approveApplication(id: $id) {
      ...LeaseFields
    }
  }
`;

export const REJECT_APPLICATION = gql`
  mutation Reject($id: ID!) {
    rejectApplication(id: $id) {
      id
      status
    }
  }
`;

export const MY_LEASES = gql`
  ${LEASE_FIELDS}
  query MyLeases {
    myLeases {
      ...LeaseFields
    }
  }
`;

export const LEASE = gql`
  ${LEASE_FIELDS}
  query Lease($id: ID!) {
    lease(id: $id) {
      ...LeaseFields
    }
  }
`;

export const PAY_PAYMENT = gql`
  mutation Pay($id: ID!) {
    payPayment(id: $id) {
      id
      status
      paidAt
    }
  }
`;

export const SYNC_LOG = gql`
  query SyncLog($limit: Int) {
    syncLog(limit: $limit) {
      id
      eventType
      entityId
      onecObject
      onecRef
      status
      error
      attempts
      createdAt
    }
  }
`;
